// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"path/filepath"
	"strings"
	"testing"
)

// F-01: a database stamped with a newer schemaVersion is refused instead of
// being opened half-understood.
func TestEnsureCoreSchemaRejectsNewerSchemaVersion(t *testing.T) {
	dir := t.TempDir()
	conn, err := OpenDatabase(filepath.Join(dir, "newer.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = conn.Close() }()
	if err := EnsureCoreSchema(conn); err != nil {
		t.Fatalf("initial bootstrap: %v", err)
	}
	if _, err := conn.Exec(`UPDATE _meta SET value = '999' WHERE key = 'schemaVersion'`); err != nil {
		t.Fatalf("stamp newer version: %v", err)
	}
	err = EnsureCoreSchema(conn)
	if err == nil || !strings.Contains(err.Error(), "newer") {
		t.Fatalf("bootstrap on a newer-schema database = %v, want a newer-version refusal", err)
	}
}

// F-02: a column added to an existing table keeps its UNIQUE guarantee through
// a unique index, because SQLite strips UNIQUE from ADD COLUMN.
func TestAddColumnIfMissingRestoresUniqueConstraint(t *testing.T) {
	conn, err := OpenDatabase(filepath.Join(t.TempDir(), "u.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Exec(`CREATE TABLE legacy (id INTEGER PRIMARY KEY)`); err != nil {
		t.Fatalf("create legacy: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO legacy (id) VALUES (1)`); err != nil {
		t.Fatalf("seed legacy: %v", err)
	}
	if err := addColumnIfMissing(conn, "legacy", "code", "TEXT UNIQUE"); err != nil {
		t.Fatalf("addColumnIfMissing: %v", err)
	}
	if _, err := conn.Exec(`UPDATE legacy SET code = 'dup' WHERE id = 1`); err != nil {
		t.Fatalf("set code: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO legacy (id, code) VALUES (2, 'dup')`); err == nil {
		t.Fatal("duplicate value accepted after adding a UNIQUE column")
	}
	var idx int
	if err := conn.QueryRow(`SELECT COUNT(1) FROM sqlite_master WHERE type='index' AND name='ux_legacy_code'`).Scan(&idx); err != nil {
		t.Fatalf("inspect index: %v", err)
	}
	if idx != 1 {
		t.Fatal("unique index ux_legacy_code missing")
	}
}

// F-01: an existing database that needs schema changes gets a VACUUM INTO
// snapshot under backups/pre-migrate-* before the bootstrap runs.
func TestEnsureCoreSchemaSnapshotsBeforeMigration(t *testing.T) {
	dir := t.TempDir()
	conn, err := OpenDatabase(filepath.Join(dir, "old.sqlite"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = conn.Close() }()
	// A partial old database: only one core table exists, so the bootstrap has
	// work to do.
	if _, err := conn.Exec(`CREATE TABLE settings (id INTEGER PRIMARY KEY, data TEXT NOT NULL)`); err != nil {
		t.Fatalf("create old table: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO settings (id, data) VALUES (1, '{}')`); err != nil {
		t.Fatalf("seed old settings: %v", err)
	}
	if err := EnsureCoreSchema(conn); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "backups", "pre-migrate-*.sqlite"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(matches) == 0 {
		t.Fatal("no pre-migration snapshot written before a schema-changing bootstrap")
	}
}

// F-03: two bootstraps against the same database serialise on BEGIN IMMEDIATE
// and both succeed (the loser no longer dies on a duplicate column).
func TestEnsureCoreSchemaConcurrentBootstrap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race.sqlite")
	conn1, err := OpenDatabase(path)
	if err != nil {
		t.Fatalf("open 1: %v", err)
	}
	defer func() { _ = conn1.Close() }()
	conn2, err := OpenDatabase(path)
	if err != nil {
		t.Fatalf("open 2: %v", err)
	}
	defer func() { _ = conn2.Close() }()

	errs := make(chan error, 2)
	go func() { errs <- EnsureCoreSchema(conn1) }()
	go func() { errs <- EnsureCoreSchema(conn2) }()
	for i := 0; i < 2; i++ {
		if err := <-errs; err != nil {
			t.Errorf("concurrent bootstrap: %v", err)
		}
	}
}
