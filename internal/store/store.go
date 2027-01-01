// Package store persists bookrr data in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
	// clock is the current time, replaced by the tests.
	clock func() time.Time
}

func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// A single connection keeps SQLite writes serialized and pragmas consistent.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, clock: time.Now}
	if err := s.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database and waits, up to a few seconds, for the
// connection still held by a query whose context was cancelled: database/sql
// releases it in the background, and SQLite removes its -wal and -shm files
// only when the connection closes.
func (s *Store) Close() error {
	err := s.db.Close()
	for deadline := time.Now().Add(5 * time.Second); s.db.Stats().OpenConnections > 0 && time.Now().Before(deadline); {
		time.Sleep(time.Millisecond)
	}
	return err
}

var migrations = []string{
	`
CREATE TABLE clients (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	url TEXT NOT NULL,
	username TEXT NOT NULL DEFAULT '',
	password TEXT NOT NULL DEFAULT '',
	skip_tls_verify INTEGER NOT NULL DEFAULT 0,
	enabled INTEGER NOT NULL DEFAULT 1,
	last_sync_at TEXT,
	last_error TEXT NOT NULL DEFAULT '',
	torrent_count INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL
);
CREATE TABLE torrents (
	hash TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	size INTEGER NOT NULL DEFAULT 0,
	tags TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '',
	tracker TEXT NOT NULL DEFAULT '',
	personal_release INTEGER NOT NULL DEFAULT 0,
	manual INTEGER NOT NULL DEFAULT 0,
	adopted_by TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	first_seen_at TEXT NOT NULL,
	last_seen_at TEXT,
	updated_at TEXT NOT NULL
);
CREATE TABLE locations (
	hash TEXT NOT NULL REFERENCES torrents(hash) ON DELETE CASCADE,
	client_id INTEGER NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
	save_path TEXT NOT NULL DEFAULT '',
	state TEXT NOT NULL DEFAULT '',
	progress REAL NOT NULL DEFAULT 0,
	ratio REAL NOT NULL DEFAULT 0,
	tags TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '',
	added_on INTEGER NOT NULL DEFAULT 0,
	seen_at TEXT NOT NULL,
	PRIMARY KEY (hash, client_id)
);
CREATE INDEX locations_client ON locations(client_id);
CREATE TABLE disks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	label TEXT NOT NULL,
	kind TEXT NOT NULL DEFAULT 'HDD',
	serial TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	capacity INTEGER NOT NULL DEFAULT 0,
	place TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE TABLE archives (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	hash TEXT NOT NULL REFERENCES torrents(hash) ON DELETE CASCADE,
	disk_id INTEGER REFERENCES disks(id) ON DELETE SET NULL,
	path TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE INDEX archives_hash ON archives(hash);
CREATE TABLE alerts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	hash TEXT NOT NULL REFERENCES torrents(hash) ON DELETE CASCADE,
	source TEXT NOT NULL,
	client_name TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	resolved_at TEXT,
	resolution TEXT NOT NULL DEFAULT ''
);
CREATE INDEX alerts_hash ON alerts(hash);
`,
	`
CREATE TABLE adopters (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	contact TEXT NOT NULL DEFAULT '',
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);
CREATE TABLE adoptions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	hash TEXT NOT NULL REFERENCES torrents(hash) ON DELETE CASCADE,
	adopter_id INTEGER NOT NULL REFERENCES adopters(id) ON DELETE CASCADE,
	notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	UNIQUE (hash, adopter_id)
);
CREATE INDEX adoptions_adopter ON adoptions(adopter_id);
INSERT OR IGNORE INTO adopters (name, created_at)
	SELECT trim(adopted_by), MIN(updated_at) FROM torrents WHERE trim(adopted_by) != '' GROUP BY trim(adopted_by) COLLATE NOCASE;
INSERT OR IGNORE INTO adoptions (hash, adopter_id, created_at)
	SELECT t.hash, a.id, t.updated_at FROM torrents t JOIN adopters a ON a.name = trim(t.adopted_by);
ALTER TABLE torrents DROP COLUMN adopted_by;
`,
	`
ALTER TABLE disks ADD COLUMN firmware TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN health TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN power_on_hours INTEGER NOT NULL DEFAULT 0;
ALTER TABLE disks ADD COLUMN smart_at TEXT;
`,
	`
ALTER TABLE torrents ADD COLUMN hash_lookup_at TEXT;
ALTER TABLE torrents ADD COLUMN hash_lookup_error TEXT NOT NULL DEFAULT '';
`,
	`
CREATE TABLE torrent_files (
	hash TEXT PRIMARY KEY REFERENCES torrents(hash) ON DELETE CASCADE,
	data BLOB NOT NULL,
	created_at TEXT NOT NULL
);
ALTER TABLE torrents ADD COLUMN tracker_url TEXT NOT NULL DEFAULT '';
-- The tracker lookup got smarter: try again the torrents it missed.
UPDATE torrents SET hash_lookup_at = NULL WHERE substr(hash, 1, 7) = 'manual-';
`,
	`
-- Names are now compared by release (formats and group): try again.
UPDATE torrents SET hash_lookup_at = NULL WHERE substr(hash, 1, 7) = 'manual-';
`,
	`
CREATE TABLE settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL DEFAULT ''
);
`,
	`
-- A cloud archive can be an S3 bucket that bookrr reads (never writes).
ALTER TABLE disks ADD COLUMN s3_endpoint TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_region TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_bucket TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_prefix TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_access_key TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_secret_key TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_scan_at TEXT;
ALTER TABLE disks ADD COLUMN s3_error TEXT NOT NULL DEFAULT '';
ALTER TABLE disks ADD COLUMN s3_objects INTEGER NOT NULL DEFAULT 0;
ALTER TABLE disks ADD COLUMN s3_size INTEGER NOT NULL DEFAULT 0;
-- Archives found in a bucket are kept in sync with it.
ALTER TABLE archives ADD COLUMN source TEXT NOT NULL DEFAULT '';
-- What the bucket holds that matches no torrent.
CREATE TABLE bucket_entries (
	disk_id INTEGER NOT NULL REFERENCES disks(id) ON DELETE CASCADE,
	path TEXT NOT NULL,
	name TEXT NOT NULL,
	size INTEGER NOT NULL DEFAULT 0,
	files INTEGER NOT NULL DEFAULT 0,
	modified_at TEXT,
	PRIMARY KEY (disk_id, path)
);
`,
	`
-- The user's uploads on the UNIT3D tracker, linked to torrents by hash.
CREATE TABLE tracker_releases (
	id INTEGER PRIMARY KEY, -- id of the torrent on the tracker
	name TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT '',
	type TEXT NOT NULL DEFAULT '',
	type_id INTEGER NOT NULL DEFAULT 0,
	resolution TEXT NOT NULL DEFAULT '',
	resolution_id INTEGER NOT NULL DEFAULT 0,
	size INTEGER NOT NULL DEFAULT 0,
	seeders INTEGER NOT NULL DEFAULT 0,
	leechers INTEGER NOT NULL DEFAULT 0,
	times_completed INTEGER NOT NULL DEFAULT 0,
	tmdb_id INTEGER NOT NULL DEFAULT 0,
	imdb_id INTEGER NOT NULL DEFAULT 0,
	tvdb_id INTEGER NOT NULL DEFAULT 0,
	personal_release INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL DEFAULT '',
	details_link TEXT NOT NULL DEFAULT '',
	hash TEXT NOT NULL DEFAULT '',
	hash_error TEXT NOT NULL DEFAULT '',
	torrent_file BLOB,
	seen_at TEXT NOT NULL,
	removed_at TEXT,
	updated_at TEXT NOT NULL
);
CREATE INDEX tracker_releases_hash ON tracker_releases(hash);
`,
	`
-- Since when an upload still on a client is seeded enough by others to be
-- archived (see archivable.go); NULL when it is not.
ALTER TABLE tracker_releases ADD COLUMN archivable_since TEXT;
`,
	`
-- Results of the checks for what is missing from a collection of the
-- user's uploads: the seasons of a series (kind "series"), later the
-- movies of a saga. One row per collection, the grid as JSON.
CREATE TABLE gap_groups (
	kind TEXT NOT NULL,
	key TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	missing INTEGER NOT NULL DEFAULT 0,
	data TEXT NOT NULL DEFAULT '{}',
	checked_at TEXT NOT NULL,
	PRIMARY KEY (kind, key)
);
`,
	`
-- The user's choices on the results of the gaps checks, kept across
-- checks: a collection or one of its qualities hidden ("hide"), marked
-- complete ("complete", value: the parts out then), a torrent of others
-- accepted for a part ("accept"), a part ignored ("ignore"), a minimum
-- quality of its own ("threshold", value: JSON). quality is the key of
-- the quality row, '' for the whole collection or every row; unit is the
-- part (TMDB id of a film, number of a season), 0 for none.
CREATE TABLE gap_marks (
	kind TEXT NOT NULL,
	group_key TEXT NOT NULL,
	action TEXT NOT NULL,
	quality TEXT NOT NULL DEFAULT '',
	unit INTEGER NOT NULL DEFAULT 0,
	torrent INTEGER NOT NULL DEFAULT 0,
	value TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	PRIMARY KEY (kind, group_key, action, quality, unit)
);
`,
	`
-- Uploads the user keeps on the clients: never archivable, whoever seeds
-- them (see archivable.go).
ALTER TABLE torrents ADD COLUMN never_archive INTEGER NOT NULL DEFAULT 0;
`,
	`
-- The collections the user follows beyond the sagas (a universe, a studio):
-- lists of films on MDBList (source "mdblist", path "user/slug"), checked
-- with the gaps checks (kind "list").
CREATE TABLE gap_lists (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	source TEXT NOT NULL,
	path TEXT NOT NULL,
	title TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	UNIQUE (source, path)
);
`,
	`
-- The .torrent files of the uploads, out of tracker_releases: in the
-- middle of its rows they were read from disk by every query on the
-- columns after them, that is by every list of torrents and of releases.
-- release_id is not the rowid, so its index answers "is there a file?"
-- without reading the files.
CREATE TABLE tracker_release_files (
	release_id INTEGER NOT NULL UNIQUE REFERENCES tracker_releases(id) ON DELETE CASCADE,
	data BLOB NOT NULL
);
INSERT INTO tracker_release_files (release_id, data)
SELECT id, torrent_file FROM tracker_releases WHERE torrent_file IS NOT NULL;
ALTER TABLE tracker_releases DROP COLUMN torrent_file;
`,
	`
-- The best resolution found with Prowlarr for each film the user uploaded
-- (film: "tmdb:603", or "imdb:133093" without a TMDB id): the release
-- that has it, or resolution '' when nothing was found.
CREATE TABLE best_resolutions (
	film TEXT PRIMARY KEY,
	resolution TEXT NOT NULL DEFAULT '',
	name TEXT NOT NULL DEFAULT '',
	indexer TEXT NOT NULL DEFAULT '',
	url TEXT NOT NULL DEFAULT '',
	results INTEGER NOT NULL DEFAULT 0,
	checked_at TEXT NOT NULL
);
`,
	`
-- The order that chose the release of best_resolutions: 0 by resolution
-- alone, 1 by type and then resolution. Films chosen with an older order
-- are searched again first.
ALTER TABLE best_resolutions ADD COLUMN ranking INTEGER NOT NULL DEFAULT 0;
`,
	`
-- The films the user plans to release (status: todo, doing, done,
-- dropped), from TMDB; source is where they were added from ('' by hand,
-- 'saga:collection:119', 'list:mdblist:user/slug'). release_id is the
-- upload that completed it. Their best resolution is in best_resolutions.
CREATE TABLE release_plan (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	tmdb_id INTEGER NOT NULL UNIQUE,
	imdb_id INTEGER NOT NULL DEFAULT 0,
	title TEXT NOT NULL DEFAULT '',
	original_title TEXT NOT NULL DEFAULT '',
	release_date TEXT NOT NULL DEFAULT '',
	poster_path TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'todo',
	source TEXT NOT NULL DEFAULT '',
	source_title TEXT NOT NULL DEFAULT '',
	note TEXT NOT NULL DEFAULT '',
	release_id INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	done_at TEXT
);
`,
	// The interface went from Italian to English: so did the disk kinds and the texts bookrr saved on the alerts.
	`
UPDATE disks SET kind = 'Tape' WHERE kind = 'Nastro';
UPDATE disks SET kind = 'Other' WHERE kind = 'Altro';
UPDATE alerts SET message = 'Removed from the client' WHERE message = 'Rimosso dal client';
UPDATE alerts SET message = 'Removed from ' || substr(message, 12) WHERE message LIKE 'Rimosso da %';
UPDATE alerts SET resolution = replace(replace(replace(replace(resolution,
	'Spostato su archivio', 'Moved to archive'), 'Spostato su ', 'Moved to '), 'Adottato da ', 'Adopted by '),
	'Eliminato definitivamente', 'Permanently deleted');
`,
	`
-- The .torrent files loaded on a film of the plan: one, or two when the
-- release is a merge of two sources (position 1 and 2). hash is the v1
-- info hash, as the clients give it: their locations say how the download
-- goes. sent_client_id is the client it was last sent to (0 never).
-- data is last: the lists never read it.
CREATE TABLE plan_torrents (
	plan_id INTEGER NOT NULL REFERENCES release_plan(id) ON DELETE CASCADE,
	position INTEGER NOT NULL,
	hash TEXT NOT NULL,
	name TEXT NOT NULL DEFAULT '',
	size INTEGER NOT NULL DEFAULT 0,
	label TEXT NOT NULL DEFAULT '',
	sent_client_id INTEGER NOT NULL DEFAULT 0,
	sent_at TEXT,
	created_at TEXT NOT NULL,
	data BLOB NOT NULL,
	PRIMARY KEY (plan_id, position),
	UNIQUE (plan_id, hash)
);
CREATE INDEX plan_torrents_hash ON plan_torrents(hash);
-- When the film became "downloaded" (its torrents complete on a client);
-- set, it is not made downloaded again by itself until they are sent again.
ALTER TABLE release_plan ADD COLUMN downloaded_at TEXT;
`,
	`
-- The Wayfinderr that rips and uploads what this client downloads: the
-- .torrent files of the plan completed on it are sent there as the source
-- .torrent of their film. Empty: none.
ALTER TABLE clients ADD COLUMN wayfinderr_url TEXT NOT NULL DEFAULT '';
ALTER TABLE clients ADD COLUMN wayfinderr_api_key TEXT NOT NULL DEFAULT '';
-- Sent to the Wayfinderr of client wayfinderr_client_id at wayfinderr_at
-- (NULL not yet); wayfinderr_error is why the last try failed. Once the
-- film is released, dropped_at is set and data emptied: the file is on
-- Wayfinderr.
ALTER TABLE plan_torrents ADD COLUMN wayfinderr_client_id INTEGER NOT NULL DEFAULT 0;
ALTER TABLE plan_torrents ADD COLUMN wayfinderr_at TEXT;
ALTER TABLE plan_torrents ADD COLUMN wayfinderr_error TEXT NOT NULL DEFAULT '';
ALTER TABLE plan_torrents ADD COLUMN dropped_at TEXT;
`,
	`
-- The pair a merge film (two .torrent files) is planned as on the
-- Wayfinderr of client client_id: Wayfinderr holds the two files as they
-- arrive and pairs them. hashes are the two planned ("a,b", sorted): when
-- the torrents of the film change, the row is old and planned again.
-- remote_id is the plan on Wayfinderr ('' not planned yet: error says why);
-- status is its status there (WAITING, PAIRED, ERROR), GONE once Wayfinderr
-- no longer has it, REMOVED when the user removed it (not planned again by
-- itself). message is what Wayfinderr says of an ERROR.
CREATE TABLE plan_merges (
	plan_id INTEGER PRIMARY KEY REFERENCES release_plan(id) ON DELETE CASCADE,
	hashes TEXT NOT NULL,
	client_id INTEGER NOT NULL DEFAULT 0,
	remote_id TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT '',
	pair_id TEXT NOT NULL DEFAULT '',
	message TEXT NOT NULL DEFAULT '',
	error TEXT NOT NULL DEFAULT '',
	planned_at TEXT,
	checked_at TEXT,
	updated_at TEXT NOT NULL
);
`,
	`
-- The film's version (Extended, Director's Cut...) for its release name on
-- Wayfinderr: NULL not chosen, '' none on purpose. Sent with its .torrent
-- files and its merge plan; plan_merges.version is the one the pair was
-- last planned with (NULL none sent), planned again when it changes.
ALTER TABLE release_plan ADD COLUMN version TEXT;
ALTER TABLE plan_merges ADD COLUMN version TEXT;
`,
	`
-- The missing films, the best versions and the release plan moved to
-- Wayfinderr in 1.0.0 (issue #110): their tables, the Wayfinderr fields
-- of the clients and their settings go (issue #111).
DROP TABLE IF EXISTS plan_merges;
DROP TABLE IF EXISTS plan_torrents;
DROP TABLE IF EXISTS release_plan;
DROP TABLE IF EXISTS best_resolutions;
DROP TABLE IF EXISTS gap_lists;
DROP TABLE IF EXISTS gap_marks;
DROP TABLE IF EXISTS gap_groups;
ALTER TABLE clients DROP COLUMN wayfinderr_url;
ALTER TABLE clients DROP COLUMN wayfinderr_api_key;
DELETE FROM settings WHERE substr(key, 1, 5) = 'gaps_' OR substr(key, 1, 5) = 'plan_'
	OR key IN ('env:BOOKRR_TMDB_API_KEY', 'env:BOOKRR_MDBLIST_API_KEY', 'env:BOOKRR_MISSING_CHECK_AT',
		'env:BOOKRR_PROWLARR_URL', 'env:BOOKRR_PROWLARR_API_KEY', 'env:BOOKRR_PROWLARR_RECHECK');
`,
	`
-- The login (issue #119): one user, set from the interface or with
-- "bookrr user set". password_hash is PBKDF2 (internal/auth), never the
-- password. A session is a cookie of the browser: token_hash is the
-- SHA-256 of its token, user_tag ties it to the user and password it was
-- opened with (see Server.authUser), so a change of either closes it.
CREATE TABLE users (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	username TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE TABLE sessions (
	token_hash TEXT PRIMARY KEY,
	user_tag TEXT NOT NULL,
	created_at TEXT NOT NULL,
	expires_at TEXT NOT NULL
);
`,
	`
-- The archived films kept in a list of another program (issue #122), one
-- row per program (service: "scrob"). address and name are the options the
-- list was confirmed with: when they change, nothing is sent until the
-- user confirms again. film_list_items are the films bookrr put in the
-- list: it never removes the others.
CREATE TABLE film_lists (
	service TEXT PRIMARY KEY,
	address TEXT NOT NULL,
	name TEXT NOT NULL,
	list_id TEXT NOT NULL,
	active INTEGER NOT NULL DEFAULT 1,
	confirmed_at TEXT NOT NULL
);
CREATE TABLE film_list_items (
	service TEXT NOT NULL REFERENCES film_lists(service) ON DELETE CASCADE,
	tmdb_id INTEGER NOT NULL,
	added_at TEXT NOT NULL,
	PRIMARY KEY (service, tmdb_id)
);
-- The TMDB id of the film typed by the user, 0 for the one of the upload.
ALTER TABLE torrents ADD COLUMN tmdb_id INTEGER NOT NULL DEFAULT 0;
`,
	`
-- Also the single seasons of the series (issue #124): season is the number
-- of the season, -1 for a film. tmdb_id alone is not enough: films and
-- series are numbered apart. seasons is 1 when the user confirmed the list
-- with them: a list confirmed before goes on with the films alone.
CREATE TABLE film_list_items_new (
	service TEXT NOT NULL REFERENCES film_lists(service) ON DELETE CASCADE,
	tmdb_id INTEGER NOT NULL,
	season INTEGER NOT NULL DEFAULT -1,
	added_at TEXT NOT NULL,
	PRIMARY KEY (service, tmdb_id, season)
);
INSERT INTO film_list_items_new (service, tmdb_id, added_at) SELECT service, tmdb_id, added_at FROM film_list_items;
DROP TABLE film_list_items;
ALTER TABLE film_list_items_new RENAME TO film_list_items;
ALTER TABLE film_lists ADD COLUMN seasons INTEGER NOT NULL DEFAULT 0;
`,
}

// compact gives back to the disk the space a migration freed (the files
// moved out of tracker_releases) when it is over a quarter of the
// database, which also puts the rows of each table next to each other.
func (s *Store) compact(ctx context.Context) error {
	var pages, free int64
	if err := s.db.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages); err != nil {
		return err
	}
	if err := s.db.QueryRowContext(ctx, "PRAGMA freelist_count").Scan(&free); err != nil {
		return err
	}
	if free*4 <= pages {
		return nil
	}
	var size int64
	if err := s.db.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size); err != nil {
		return err
	}
	slog.Info("database compaction", "MB", pages*size>>20, "freeMB", free*size>>20)
	if _, err := s.db.ExecContext(ctx, "VACUUM"); err != nil {
		return err
	}
	// In WAL mode the compacted database is first written to the WAL: move
	// it into the file now and empty the WAL, or it would take the space
	// just freed until bookrr stops.
	_, err := s.db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	return err
}

func (s *Store) migrate(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == len(migrations) {
		return nil
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	if err := s.compact(ctx); err != nil {
		// Only space is lost, the data is all there: no reason to stop.
		slog.Warn("database compaction", "err", err)
	}
	return nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// NormalizeTags turns qBittorrent's "a, b" tag list into a trimmed, comma-joined string.
func NormalizeTags(raw string) string {
	return strings.Join(SplitTags(raw), ",")
}

func SplitTags(raw string) []string {
	out := []string{}
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// HasTag reports whether the tag list contains tag, ignoring case.
func HasTag(raw, tag string) bool {
	for _, t := range SplitTags(raw) {
		if strings.EqualFold(t, tag) {
			return true
		}
	}
	return false
}

func nullStr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	return &ns.String
}
