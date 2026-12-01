package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestMigrateAddsSizeColumnToOldTransfers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE transfers (
			id TEXT PRIMARY KEY,
			device_id TEXT NOT NULL,
			action TEXT NOT NULL,
			path TEXT NOT NULL,
			status TEXT NOT NULL,
			error TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);
		CREATE TABLE settings (id INTEGER PRIMARY KEY CHECK (id = 1), share_path TEXT NOT NULL DEFAULT '');
		INSERT INTO settings (id, share_path) VALUES (1, '');
		INSERT INTO transfers (id, device_id, action, path, status, error, created_at)
		VALUES ('old-1', 'dev-1', 'upload', 'legacy.txt', 'success', '', '2026-01-01T00:00:00Z');
	`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	st, err := OpenPath(path)
	if err != nil {
		t.Fatalf("open/migrate: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	var count int
	if err := st.DB.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('transfers') WHERE name = 'size'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("size column missing after migrate, count=%d", count)
	}

	var size sql.NullInt64
	if err := st.DB.QueryRow(`SELECT size FROM transfers WHERE id = 'old-1'`).Scan(&size); err != nil {
		t.Fatal(err)
	}
	if size.Valid {
		t.Fatalf("legacy row should have NULL size, got %d", size.Int64)
	}

	// Opening again must succeed even though the column already exists.
	st.Close()
	st2, err := OpenPath(path)
	if err != nil {
		t.Fatalf("re-open after size exists: %v", err)
	}
	st2.Close()
}
