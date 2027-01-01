// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// F-05: the restore copies by column NAME over the intersection, so a backup
// whose column order differs lands values in the right columns, and backup-only
// columns are reported as skipped.
func TestRestoreFromSQLiteBackupMapsColumnsByName(t *testing.T) {
	dir := t.TempDir()
	livePath := filepath.Join(dir, "live.sqlite")
	live, err := OpenDatabase(livePath)
	if err != nil {
		t.Fatalf("open live: %v", err)
	}
	defer func() { _ = live.Close() }()
	repo := NewRepo(live)
	if _, err := live.Exec(`CREATE TABLE t (id TEXT PRIMARY KEY, name TEXT, extra TEXT)`); err != nil {
		t.Fatalf("create live table: %v", err)
	}

	bakPath := filepath.Join(dir, "bak.sqlite")
	bak, err := sql.Open("sqlite", bakPath)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	if _, err := bak.Exec(`CREATE TABLE t (name TEXT, id TEXT, legacy TEXT)`); err != nil {
		t.Fatalf("create backup table: %v", err)
	}
	if _, err := bak.Exec(`INSERT INTO t (name, id, legacy) VALUES ('alpha', 'row1', 'old')`); err != nil {
		t.Fatalf("seed backup: %v", err)
	}
	_ = bak.Close()

	report, err := repo.RestoreFromSQLiteBackupReport(context.Background(), bakPath)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	var id, name string
	var extra sql.NullString
	if err := live.QueryRow(`SELECT id, name, extra FROM t`).Scan(&id, &name, &extra); err != nil {
		t.Fatalf("read restored row: %v", err)
	}
	if id != "row1" || name != "alpha" {
		t.Fatalf("restored row = id %q name %q, want row1/alpha (columns paired by name, not position)", id, name)
	}
	if extra.Valid {
		t.Errorf("extra = %v, want NULL (live-only column)", extra)
	}
	if len(report.Tables) != 1 || report.Tables[0] != "t" {
		t.Errorf("report.Tables = %v, want [t]", report.Tables)
	}
	if got := report.SkippedColumns["t"]; len(got) != 1 || got[0] != "legacy" {
		t.Errorf("report.SkippedColumns[t] = %v, want [legacy]", got)
	}
	if report.Snapshot == "" {
		t.Error("no pre-restore snapshot reported")
	}
}

// F-05: a table with no column names in common fails with a report naming both
// column lists, and the live data is left untouched.
func TestRestoreFromSQLiteBackupRejectsNoCommonColumns(t *testing.T) {
	dir := t.TempDir()
	live, err := OpenDatabase(filepath.Join(dir, "live.sqlite"))
	if err != nil {
		t.Fatalf("open live: %v", err)
	}
	defer func() { _ = live.Close() }()
	repo := NewRepo(live)
	if _, err := live.Exec(`CREATE TABLE t (a TEXT)`); err != nil {
		t.Fatalf("create live table: %v", err)
	}
	if _, err := live.Exec(`INSERT INTO t (a) VALUES ('keep')`); err != nil {
		t.Fatalf("seed live: %v", err)
	}
	bakPath := filepath.Join(dir, "bak.sqlite")
	bak, err := sql.Open("sqlite", bakPath)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	if _, err := bak.Exec(`CREATE TABLE t (x TEXT)`); err != nil {
		t.Fatalf("create backup table: %v", err)
	}
	if _, err := bak.Exec(`INSERT INTO t (x) VALUES ('other')`); err != nil {
		t.Fatalf("seed backup: %v", err)
	}
	_ = bak.Close()

	_, err = repo.RestoreFromSQLiteBackupReport(context.Background(), bakPath)
	if err == nil || !strings.Contains(err.Error(), "no columns in common") {
		t.Fatalf("restore err = %v, want a no-columns-in-common report", err)
	}
	var got string
	if err := live.QueryRow(`SELECT a FROM t`).Scan(&got); err != nil || got != "keep" {
		t.Fatalf("live row = %q (err %v), want it untouched after the refused restore", got, err)
	}
}

// F-05: a file that is not a valid SQLite database fails the integrity check
// before any live table is touched.
func TestRestoreFromSQLiteBackupRejectsCorruptFile(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	path := filepath.Join(t.TempDir(), "corrupt.sqlite")
	if err := os.WriteFile(path, []byte("not a sqlite database at all"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if err := repo.RestoreFromSQLiteBackup(context.Background(), path); err == nil {
		t.Fatal("a corrupt backup file must be refused")
	}
}
