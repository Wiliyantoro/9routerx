// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

// An existing column without its UNIQUE constraint must still get the index.
func TestAddColumnIfMissingRestoresUniqueIndexOnExistingColumn(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	conn := repo.RawDB()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`CREATE TABLE t_unique (code TEXT)`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_unique (code) VALUES ('a')`); err != nil {
		t.Fatalf("seed row: %v", err)
	}

	if err := addColumnIfMissing(conn, "t_unique", "code", "TEXT UNIQUE"); err != nil {
		t.Fatalf("addColumnIfMissing: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_unique (code) VALUES ('a')`); err == nil {
		t.Fatal("duplicate value accepted: unique index was not restored")
	}
}

// A column already protected by a primary key or its own unique index must not
// get a second index just because the declaration repeats the constraint.
func TestAddColumnIfMissingSkipsRedundantUniqueIndex(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	conn := repo.RawDB()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`CREATE TABLE t_pk (id INTEGER PRIMARY KEY, code TEXT UNIQUE)`); err != nil {
		t.Fatalf("create table: %v", err)
	}

	for _, c := range []struct{ name, def string }{
		{"id", "INTEGER PRIMARY KEY"},
		{"code", "TEXT UNIQUE"},
	} {
		if err := addColumnIfMissing(conn, "t_pk", c.name, c.def); err != nil {
			t.Fatalf("addColumnIfMissing(%s): %v", c.name, err)
		}
	}

	var count int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name LIKE 'ux_t_pk_%'`).Scan(&count); err != nil {
		t.Fatalf("count indexes: %v", err)
	}
	if count != 0 {
		t.Fatalf("created %d redundant ux_ indexes on already-constrained columns", count)
	}
}

// A composite unique index does not make its first column unique on its own.
func TestAddColumnIfMissingKeepsUniqueIndexForCompositeConstraint(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	conn := repo.RawDB()
	conn.SetMaxOpenConns(1)
	if _, err := conn.Exec(`CREATE TABLE t_comp (a TEXT, b TEXT, UNIQUE(a, b))`); err != nil {
		t.Fatalf("create table: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_comp (a, b) VALUES ('x', '1')`); err != nil {
		t.Fatalf("seed row: %v", err)
	}

	if err := addColumnIfMissing(conn, "t_comp", "a", "TEXT UNIQUE"); err != nil {
		t.Fatalf("addColumnIfMissing: %v", err)
	}
	if _, err := conn.Exec(`INSERT INTO t_comp (a, b) VALUES ('x', '2')`); err == nil {
		t.Fatal("duplicate value in first column accepted: composite index treated as a single-column guarantee")
	}
}
