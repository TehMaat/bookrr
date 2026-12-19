package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// PublishExportFormat is the version of the export of the plan and of the
// missing films: Wayfinderr reads it to import them (issue #109). A change
// that drops or renames a field raises it.
const PublishExportFormat = 1

// PublishTables are the tables of the release plan and of the missing films
// that move to Wayfinderr, exported whole, in this order (parents first).
var PublishTables = []string{
	"release_plan", "plan_torrents", "plan_merges",
	"gap_groups", "gap_marks", "gap_lists",
	"best_resolutions",
}

// ExportClient is a client as the export names it: the plan refers to
// clients by id, Wayfinderr matches them by name. No address or credentials.
type ExportClient struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PublishExport is every row of the plan and of the missing films, with the
// options of the missing films (minimum qualities, banned groups) and the
// client the plan sends to. Blobs (the .torrent files) come out in base64.
type PublishExport struct {
	Format     int                         `json:"format"`
	ExportedAt string                      `json:"exportedAt"`
	Version    string                      `json:"bookrrVersion"`
	Tables     map[string][]map[string]any `json:"tables"`
	Settings   map[string]string           `json:"settings"`
	Clients    []ExportClient              `json:"clients"`
}

// exportedSetting says whether a saved option belongs to the plan or to the
// missing films. The options of the configuration ("env:…") stay out: they
// hold the API keys.
func exportedSetting(key string) bool {
	return key == keyPlanClientID || strings.HasPrefix(key, "gaps_")
}

// ExportPublish reads the plan and the missing films for Wayfinderr, in one
// read transaction so that the tables agree with each other.
func (s *Store) ExportPublish(ctx context.Context, version string) (PublishExport, error) {
	out := PublishExport{
		Format: PublishExportFormat, ExportedAt: time.Now().UTC().Format(time.RFC3339), Version: version,
		Tables: map[string][]map[string]any{}, Settings: map[string]string{}, Clients: []ExportClient{},
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	for _, table := range PublishTables {
		rows, err := dumpTable(ctx, tx, table)
		if err != nil {
			return out, fmt.Errorf("%s: %w", table, err)
		}
		out.Tables[table] = rows
	}
	rows, err := tx.QueryContext(ctx, `SELECT key, value FROM settings ORDER BY key`)
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			rows.Close()
			return out, err
		}
		if exportedSetting(k) {
			out.Settings[k] = v
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return out, err
	}
	crows, err := tx.QueryContext(ctx, `SELECT id, name FROM clients ORDER BY id`)
	if err != nil {
		return out, err
	}
	defer crows.Close()
	for crows.Next() {
		var c ExportClient
		if err := crows.Scan(&c.ID, &c.Name); err != nil {
			return out, err
		}
		out.Clients = append(out.Clients, c)
	}
	return out, crows.Err()
}

// dumpTable returns every row of a table as column → value, in the order of
// its rowid (or of its key, for the tables without one).
func dumpTable(ctx context.Context, tx *sql.Tx, table string) ([]map[string]any, error) {
	rows, err := tx.QueryContext(ctx, `SELECT * FROM `+table) // table is one of PublishTables
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			row[c] = vals[i]
		}
		out = append(out, row)
	}
	return out, rows.Err()
}
