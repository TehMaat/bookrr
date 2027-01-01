package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type Location struct {
	ClientID   int64   `json:"clientId"`
	ClientName string  `json:"clientName"`
	SavePath   string  `json:"savePath"`
	State      string  `json:"state"`
	Progress   float64 `json:"progress"`
	Ratio      float64 `json:"ratio"`
	Tags       string  `json:"tags"`
	Category   string  `json:"category"`
	AddedOn    int64   `json:"addedOn"`
	SeenAt     string  `json:"seenAt"`
}

type Archive struct {
	ID         int64  `json:"id"`
	DiskID     *int64 `json:"diskId"`
	DiskLabel  string `json:"diskLabel"`
	DiskSerial string `json:"diskSerial"`
	DiskKind   string `json:"diskKind"`
	Path       string `json:"path"`
	Notes      string `json:"notes"`
	CreatedAt  string `json:"createdAt"`
	// "s3" when found in the disk's bucket: kept in sync with it by the scans.
	Source string `json:"source"`
	hash   string
}

type Alert struct {
	ID          int64   `json:"id"`
	Hash        string  `json:"hash"`
	TorrentName string  `json:"torrentName"`
	Source      string  `json:"source"`
	ClientName  string  `json:"clientName"`
	Message     string  `json:"message"`
	CreatedAt   string  `json:"createdAt"`
	ResolvedAt  *string `json:"resolvedAt"`
	Resolution  string  `json:"resolution"`
}

type Torrent struct {
	Hash            string     `json:"hash"`
	Name            string     `json:"name"`
	Size            int64      `json:"size"`
	Tags            []string   `json:"tags"`
	Category        string     `json:"category"`
	Tracker         string     `json:"tracker"`
	PersonalRelease bool       `json:"personalRelease"`
	Manual          bool       `json:"manual"`
	Notes           string     `json:"notes"`
	FirstSeenAt     string     `json:"firstSeenAt"`
	LastSeenAt      *string    `json:"lastSeenAt"`
	UpdatedAt       string     `json:"updatedAt"`
	HashLookupAt    *string    `json:"hashLookupAt"`
	HashLookupError string     `json:"hashLookupError"`
	TrackerURL      string     `json:"trackerUrl"`
	HasTorrentFile  bool       `json:"hasTorrentFile"`
	Locations       []Location `json:"locations"`
	Archives        []Archive  `json:"archives"`
	Adoptions       []Adoption `json:"adoptions"`
	OpenAlert       *Alert     `json:"openAlert"`
	Duplicate       bool       `json:"duplicate"`
	Status          string     `json:"status"`
	// How the upload with this hash on the tracker stands against the
	// archive rule; nil when it is not on a client or not an upload.
	Archivable *Archivability `json:"archivable"`
	// The counters of the upload with this hash on the tracker, wherever the
	// torrent is; nil when it is not an upload still on the tracker.
	Peers *Peers `json:"peers"`
	// TMDB id of the film, or series, typed by the user, 0 to use the one of the upload
	// (see ArchivedTitles).
	TmdbID int64 `json:"tmdbId"`
	// The user keeps it on the clients (see SetNeverArchive).
	neverArchive bool
}

// Status values exposed to the UI.
const (
	StatusClient   = "client"
	StatusMissing  = "missing"
	StatusArchived = "archived"
	StatusAdopted  = "adopted"
	StatusUnknown  = "unknown"
)

func (t *Torrent) finalize() {
	t.Duplicate = len(t.Locations) > 1
	switch {
	case len(t.Locations) > 0:
		t.Status = StatusClient
	case t.OpenAlert != nil:
		t.Status = StatusMissing
	case len(t.Archives) > 0:
		t.Status = StatusArchived
	case len(t.Adoptions) > 0:
		t.Status = StatusAdopted
	default:
		t.Status = StatusUnknown
	}
}

const torrentCols = `hash, name, size, tags, category, tracker, personal_release, manual, notes, first_seen_at, last_seen_at, updated_at, hash_lookup_at, hash_lookup_error, tracker_url,
	EXISTS (SELECT 1 FROM torrent_files f WHERE f.hash = torrents.hash), never_archive, tmdb_id`

func scanTorrent(row interface{ Scan(...any) error }) (Torrent, error) {
	var t Torrent
	var tags string
	var last, lookup sql.NullString
	err := row.Scan(&t.Hash, &t.Name, &t.Size, &tags, &t.Category, &t.Tracker, &t.PersonalRelease, &t.Manual, &t.Notes, &t.FirstSeenAt, &last, &t.UpdatedAt, &lookup, &t.HashLookupError, &t.TrackerURL, &t.HasTorrentFile, &t.neverArchive, &t.TmdbID)
	t.Tags = SplitTags(tags)
	t.LastSeenAt = nullStr(last)
	t.HashLookupAt = nullStr(lookup)
	t.Locations = []Location{}
	t.Archives = []Archive{}
	t.Adoptions = []Adoption{}
	return t, err
}

// ListTorrents returns every known torrent with its locations, archives and open alert.
func (s *Store) ListTorrents(ctx context.Context) ([]Torrent, error) {
	return s.loadTorrents(ctx, "")
}

func (s *Store) GetTorrent(ctx context.Context, hash string) (Torrent, error) {
	ts, err := s.loadTorrents(ctx, hash)
	if err != nil {
		return Torrent{}, err
	}
	if len(ts) == 0 {
		return Torrent{}, ErrNotFound
	}
	return ts[0], nil
}

func (s *Store) loadTorrents(ctx context.Context, hash string) ([]Torrent, error) {
	where, args := "", []any{}
	if hash != "" {
		where, args = " WHERE hash = ?", []any{hash}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+torrentCols+` FROM torrents`+where+` ORDER BY name COLLATE NOCASE`, args...)
	if err != nil {
		return nil, err
	}
	out := []Torrent{}
	idx := map[string]int{}
	for rows.Next() {
		t, err := scanTorrent(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		idx[t.Hash] = len(out)
		out = append(out, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	lwhere := ""
	if hash != "" {
		lwhere = " WHERE l.hash = ?"
	}
	rows, err = s.db.QueryContext(ctx, `
SELECT l.hash, l.client_id, c.name, l.save_path, l.state, l.progress, l.ratio, l.tags, l.category, l.added_on, l.seen_at
FROM locations l JOIN clients c ON c.id = l.client_id`+lwhere+` ORDER BY c.name COLLATE NOCASE`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var h string
		var l Location
		if err := rows.Scan(&h, &l.ClientID, &l.ClientName, &l.SavePath, &l.State, &l.Progress, &l.Ratio, &l.Tags, &l.Category, &l.AddedOn, &l.SeenAt); err != nil {
			rows.Close()
			return nil, err
		}
		if i, ok := idx[h]; ok {
			out[i].Locations = append(out[i].Locations, l)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	archives, err := s.listArchives(ctx, hash)
	if err != nil {
		return nil, err
	}
	for _, a := range archives {
		if i, ok := idx[a.hash]; ok {
			out[i].Archives = append(out[i].Archives, a)
		}
	}

	adoptions, err := s.listAdoptions(ctx, hash)
	if err != nil {
		return nil, err
	}
	for _, a := range adoptions {
		if i, ok := idx[a.hash]; ok {
			out[i].Adoptions = append(out[i].Adoptions, a)
		}
	}

	alerts, err := s.ListAlerts(ctx, true, hash)
	if err != nil {
		return nil, err
	}
	for _, a := range alerts {
		if i, ok := idx[a.Hash]; ok && out[i].OpenAlert == nil {
			a := a
			out[i].OpenAlert = &a
		}
	}

	releases, err := s.liveReleases(ctx, hash)
	if err != nil {
		return nil, err
	}
	rule, err := s.archiveRule(ctx)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	for i := range out {
		out[i].finalize()
		if r, ok := releases[out[i].Hash]; ok {
			out[i].Peers = r.peers()
			out[i].Archivable = assessArchivable(r, locationsSeedLocs(out[i].Locations), rule, now).neverArchive(out[i].neverArchive)
		}
	}
	return out, nil
}

func locationsSeedLocs(ls []Location) []seedLoc {
	out := make([]seedLoc, len(ls))
	for i, l := range ls {
		out[i] = seedLoc{state: l.State, progress: l.Progress}
	}
	return out
}

func (s *Store) listArchives(ctx context.Context, hash string) ([]Archive, error) {
	where, args := "", []any{}
	if hash != "" {
		where, args = " WHERE a.hash = ?", []any{hash}
	}
	rows, err := s.db.QueryContext(ctx, `
SELECT a.id, a.hash, a.disk_id, COALESCE(d.label, ''), COALESCE(d.serial, ''), COALESCE(d.kind, ''), a.path, a.notes, a.created_at, a.source
FROM archives a LEFT JOIN disks d ON d.id = a.disk_id`+where+` ORDER BY a.created_at`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Archive{}
	for rows.Next() {
		var a Archive
		var disk sql.NullInt64
		if err := rows.Scan(&a.ID, &a.hash, &disk, &a.DiskLabel, &a.DiskSerial, &a.DiskKind, &a.Path, &a.Notes, &a.CreatedAt, &a.Source); err != nil {
			return nil, err
		}
		if disk.Valid {
			a.DiskID = &disk.Int64
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type TorrentInput struct {
	Hash            string   `json:"hash"`
	Name            string   `json:"name"`
	Size            int64    `json:"size"`
	Tags            []string `json:"tags"`
	Category        string   `json:"category"`
	Tracker         string   `json:"tracker"`
	PersonalRelease bool     `json:"personalRelease"`
	Notes           string   `json:"notes"`
}

var ErrExists = errors.New("already exists")

// ManualInput is a torrent added by hand, optionally already moved to a disk
// or adopted. The "Aggiungi" form and the bulk import both create torrents
// through it, so the stored data is the same whichever way it was entered.
type ManualInput struct {
	TorrentInput
	Archive  *ArchiveInput  `json:"archive"`
	Adoption *AdoptionInput `json:"adoption"`
}

func (in ManualInput) HasArchive() bool {
	return in.Archive != nil && (in.Archive.DiskID != nil || in.Archive.Path != "")
}

func (in ManualInput) HasAdoption() bool { return in.Adoption != nil && in.Adoption.AdopterID != 0 }

func (s *Store) CreateManualTorrent(ctx context.Context, in ManualInput) (Torrent, error) {
	if err := s.ImportManualTorrents(ctx, []ManualInput{in}); err != nil {
		var re *RowError
		if errors.As(err, &re) {
			err = re.Err
		}
		return Torrent{}, err
	}
	return s.GetTorrent(ctx, in.Hash)
}

// RowError tells which item of a bulk import failed.
type RowError struct {
	Row int
	Err error
}

func (e *RowError) Error() string { return e.Err.Error() }
func (e *RowError) Unwrap() error { return e.Err }

// ImportManualTorrents creates every torrent, or none of them if one fails.
func (s *Store) ImportManualTorrents(ctx context.Context, ins []ManualInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, in := range ins {
		if err := createManual(ctx, tx, in); err != nil {
			return &RowError{Row: i, Err: err}
		}
	}
	return tx.Commit()
}

func createManual(ctx context.Context, tx txLike, in ManualInput) error {
	ts := now()
	_, err := tx.ExecContext(ctx, `
INSERT INTO torrents (hash, name, size, tags, category, tracker, personal_release, manual, notes, first_seen_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
		in.Hash, in.Name, in.Size, strings.Join(in.Tags, ","), in.Category, in.Tracker, boolInt(in.PersonalRelease), in.Notes, ts, ts)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrExists
		}
		return err
	}
	if in.HasArchive() {
		if err := addArchive(ctx, tx, in.Hash, *in.Archive); err != nil {
			return err
		}
		desc, err := describeArchive(ctx, tx, *in.Archive)
		if err != nil {
			return err
		}
		if err := resolveOpenAlerts(ctx, tx, in.Hash, desc); err != nil {
			return err
		}
	}
	if in.HasAdoption() {
		if err := addAdoption(ctx, tx, in.Hash, *in.Adoption); err != nil {
			return err
		}
		desc, err := describeAdoption(ctx, tx, *in.Adoption)
		if err != nil {
			return err
		}
		if err := resolveOpenAlerts(ctx, tx, in.Hash, desc); err != nil {
			return err
		}
	}
	return nil
}

// TorrentExists reports whether bookrr already knows the hash.
func (s *Store) TorrentExists(ctx context.Context, hash string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM torrents WHERE hash = ?`, hash).Scan(&n)
	return n > 0, err
}

// TorrentPatch holds user-editable fields; nil means "unchanged".
type TorrentPatch struct {
	Name            *string   `json:"name"`
	Size            *int64    `json:"size"`
	Tags            *[]string `json:"tags"`
	Category        *string   `json:"category"`
	PersonalRelease *bool     `json:"personalRelease"`
	Notes           *string   `json:"notes"`
	TmdbID          *int64    `json:"tmdbId"`
}

var ErrInvalidTmdbID = errors.New("invalid TMDB id: a number, 0 for none")

func (s *Store) UpdateTorrent(ctx context.Context, hash string, p TorrentPatch) (Torrent, error) {
	if p.TmdbID != nil && *p.TmdbID < 0 {
		return Torrent{}, ErrInvalidTmdbID
	}
	sets, args := []string{}, []any{}
	add := func(col string, v any) { sets = append(sets, col+" = ?"); args = append(args, v) }
	if p.Name != nil {
		add("name", *p.Name)
	}
	if p.Size != nil {
		add("size", *p.Size)
	}
	if p.Tags != nil {
		add("tags", strings.Join(SplitTags(strings.Join(*p.Tags, ",")), ","))
	}
	if p.Category != nil {
		add("category", *p.Category)
	}
	if p.PersonalRelease != nil {
		add("personal_release", boolInt(*p.PersonalRelease))
	}
	if p.Notes != nil {
		add("notes", *p.Notes)
	}
	if p.TmdbID != nil {
		add("tmdb_id", *p.TmdbID)
	}
	add("updated_at", now())
	args = append(args, hash)
	res, err := s.db.ExecContext(ctx, `UPDATE torrents SET `+strings.Join(sets, ", ")+` WHERE hash = ?`, args...)
	if err != nil {
		return Torrent{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Torrent{}, ErrNotFound
	}
	return s.GetTorrent(ctx, hash)
}

var ErrOnClient = errors.New("the torrent is still on a client")

func (s *Store) DeleteTorrent(ctx context.Context, hash string) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM locations WHERE hash = ?`, hash).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrOnClient
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM torrents WHERE hash = ?`, hash)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

var ErrLastCopy = errors.New("it is not complete on any other client: this is the only copy")

// CheckRemovableLocation verifies that the torrent is on the given client and
// that at least one other client holds a complete copy, so removing it from
// this client never loses the torrent.
func (s *Store) CheckRemovableLocation(ctx context.Context, hash string, clientID int64) error {
	var here, elsewhere int
	err := s.db.QueryRowContext(ctx, `
SELECT
	COUNT(*) FILTER (WHERE client_id = ?),
	COUNT(*) FILTER (WHERE client_id != ? AND progress >= 1)
FROM locations WHERE hash = ?`, clientID, clientID, hash).Scan(&here, &elsewhere)
	if err != nil {
		return err
	}
	if here == 0 {
		return ErrNotFound
	}
	if elsewhere == 0 {
		return ErrLastCopy
	}
	return nil
}

// RemoveLocation forgets that the torrent is on the given client, after it
// has been deleted there. The torrent is still on another client, so no
// alert is needed.
func (s *Store) RemoveLocation(ctx context.Context, hash string, clientID int64) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM locations WHERE hash = ? AND client_id = ?`, hash, clientID); err != nil {
		return err
	}
	return s.RefreshArchivable(ctx)
}

type ArchiveInput struct {
	DiskID *int64 `json:"diskId"`
	Path   string `json:"path"`
	Notes  string `json:"notes"`
}

// AddArchive records that the torrent was moved to a disk. A move answers
// any open "where did it go?" alert for the torrent.
func (s *Store) AddArchive(ctx context.Context, hash string, in ArchiveInput) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := addArchive(ctx, tx, hash, in); err != nil {
		return err
	}
	desc, err := describeArchive(ctx, tx, in)
	if err != nil {
		return err
	}
	if err := resolveOpenAlerts(ctx, tx, hash, desc); err != nil {
		return err
	}
	return tx.Commit()
}

// describeArchive renders a move as "Spostato su Disco (SN 123) · /path".
func describeArchive(ctx context.Context, q txLike, in ArchiveInput) (string, error) {
	where := "archive"
	if in.DiskID != nil {
		var label, serial string
		err := q.QueryRowContext(ctx, `SELECT label, serial FROM disks WHERE id = ?`, *in.DiskID).Scan(&label, &serial)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return "", err
		}
		if label != "" {
			where = label
			if serial != "" {
				where += " (SN " + serial + ")"
			}
		}
	}
	desc := "Moved to " + where
	if in.Path != "" {
		desc += " · " + in.Path
	}
	return desc, nil
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func addArchive(ctx context.Context, db execer, hash string, in ArchiveInput) error {
	_, err := db.ExecContext(ctx, `INSERT INTO archives (hash, disk_id, path, notes, created_at) VALUES (?, ?, ?, ?, ?)`,
		hash, in.DiskID, in.Path, in.Notes, now())
	if err != nil && strings.Contains(err.Error(), "FOREIGN KEY") {
		return ErrNotFound
	}
	return err
}

func (s *Store) UpdateArchive(ctx context.Context, id int64, in ArchiveInput) error {
	res, err := s.db.ExecContext(ctx, `UPDATE archives SET disk_id = ?, path = ?, notes = ? WHERE id = ?`, in.DiskID, in.Path, in.Notes, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteArchive(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM archives WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// TaggedLocation is a torrent on a client with the release tag, written as
// it is on that client.
type TaggedLocation struct {
	Hash     string
	ClientID int64
	Tag      string
}

// ReleaseTagLocations returns the clients where the given torrents carry the
// release tag.
func (s *Store) ReleaseTagLocations(ctx context.Context, hashes []string, releaseTag string) ([]TaggedLocation, error) {
	want := map[string]bool{}
	for _, h := range hashes {
		want[h] = true
	}
	rows, err := s.db.QueryContext(ctx, `SELECT hash, client_id, tags FROM locations ORDER BY client_id, hash`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TaggedLocation{}
	for rows.Next() {
		var l TaggedLocation
		var tags string
		if err := rows.Scan(&l.Hash, &l.ClientID, &tags); err != nil {
			return nil, err
		}
		if !want[l.Hash] {
			continue
		}
		for _, t := range SplitTags(tags) {
			if strings.EqualFold(t, releaseTag) {
				l.Tag = t
				out = append(out, l)
				break
			}
		}
	}
	return out, rows.Err()
}

// UnflagPersonalReleases takes the given torrents out of the personal
// releases: the release tag is dropped from their tags and from the
// locations where it was removed on the client (done). A torrent still
// tagged on another client keeps the flag, as the next sync would set it
// again. It returns how many torrents lost the flag.
func (s *Store) UnflagPersonalReleases(ctx context.Context, hashes []string, done []TaggedLocation, releaseTag string) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	for _, l := range done {
		var tags string
		err := tx.QueryRowContext(ctx, `SELECT tags FROM locations WHERE hash = ? AND client_id = ?`, l.Hash, l.ClientID).Scan(&tags)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE locations SET tags = ? WHERE hash = ? AND client_id = ?`,
			withoutTag(tags, releaseTag), l.Hash, l.ClientID); err != nil {
			return 0, err
		}
	}

	ts, n := now(), 0
	for _, h := range hashes {
		var tags string
		var personal bool
		err := tx.QueryRowContext(ctx, `
SELECT tags, personal_release FROM torrents t WHERE hash = ? AND NOT EXISTS (
	SELECT 1 FROM locations l WHERE l.hash = t.hash
	AND instr(',' || lower(l.tags) || ',', ',' || lower(?) || ',') > 0)`, h, releaseTag).Scan(&tags, &personal)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE torrents SET personal_release = 0, tags = ?, updated_at = ? WHERE hash = ?`,
			withoutTag(tags, releaseTag), ts, h); err != nil {
			return 0, err
		}
		if personal {
			n++
		}
	}
	return n, tx.Commit()
}

// withoutTag returns the tag list without tag, ignoring case.
func withoutTag(raw, tag string) string {
	out := []string{}
	for _, t := range SplitTags(raw) {
		if !strings.EqualFold(t, tag) {
			out = append(out, t)
		}
	}
	return strings.Join(out, ",")
}
