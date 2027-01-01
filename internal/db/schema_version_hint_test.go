// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"path/filepath"
	"strings"
	"testing"
)

// TASK-9RX-BUMP-READY-r2 PR-7: the schemaVersion refusal keeps the word
// "newer" (existing F-01 test asserts it) and also points at a DATA_DIR /
// DB_PATH conflict, because the same refusal shows up when another
// application with a different appVersion occupies the default data directory.
func TestNewerSchemaRefusalHintsAtDataDirConflict(t *testing.T) {
	dir := t.TempDir()
	conn, err := OpenDatabase(filepath.Join(dir, "newer-hint.sqlite"))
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
	if err == nil {
		t.Fatal("bootstrap on a newer-schema database succeeded, want refusal")
	}
	msg := err.Error()
	if !strings.Contains(msg, "newer") {
		t.Fatalf("refusal lost the word %q: %s", "newer", msg)
	}
	if !strings.Contains(msg, "DATA_DIR") {
		t.Fatalf("refusal does not mention DATA_DIR: %s", msg)
	}
	if !strings.Contains(msg, "DB_PATH") {
		t.Fatalf("refusal does not mention DB_PATH: %s", msg)
	}
}
