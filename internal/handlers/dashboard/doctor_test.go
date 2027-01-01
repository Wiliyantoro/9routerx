// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	"database/sql"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// The backup directory can be writable by a local user with fewer privileges
// than the gateway. The probe must create its own unique file instead of
// opening a fixed name that a planted symlink can point at the database.
func TestDoctorProbeDoesNotFollowSymlink(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim.txt")
	if err := os.WriteFile(victim, []byte("keep"), 0o600); err != nil {
		t.Fatalf("seed victim: %v", err)
	}
	plant := filepath.Join(dir, ".doctor-probe")
	if err := os.Symlink(victim, plant); err != nil {
		// Windows without developer mode cannot create symlinks; a hard link
		// exercises the same "fixed name opens someone else's file" defect.
		if err := os.Link(victim, plant); err != nil {
			t.Skipf("links unsupported here: %v", err)
		}
	}
	if err := repo.SetAutoBackupConfig(context.Background(), db.AutoBackupConfig{IntervalHours: 24, Destination: dir}); err != nil {
		t.Fatalf("set backup destination: %v", err)
	}

	rec := httptest.NewRecorder()
	NewDashboardHandler(repo).HandleGetDoctor(rec, httptest.NewRequest(http.MethodGet, "/api/doctor", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	got, err := os.ReadFile(victim)
	if err != nil {
		t.Fatalf("read victim: %v", err)
	}
	if string(got) != "keep" {
		t.Fatalf("probe followed the symlink and overwrote %s: %q", victim, got)
	}
}

func doctorCheckByName(t *testing.T, repo *db.Repo, name string) doctorCheck {
	t.Helper()
	rec := httptest.NewRecorder()
	NewDashboardHandler(repo).HandleGetDoctor(rec, httptest.NewRequest(http.MethodGet, "/api/doctor", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Checks []doctorCheck `json:"checks"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode doctor response: %v", err)
	}
	for _, c := range body.Checks {
		if c.Name == name {
			return c
		}
	}
	t.Fatalf("check %q missing from %+v", name, body.Checks)
	return doctorCheck{}
}

func TestDoctorDatabaseReportsActualJournalMode(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if _, err := repo.RawDB().Exec("PRAGMA journal_mode=DELETE"); err != nil {
		t.Fatalf("set journal mode: %v", err)
	}
	c := doctorCheckByName(t, repo, "database")
	if c.Status != "pass" {
		t.Fatalf("status = %q, detail = %q", c.Status, c.Detail)
	}
	if !strings.Contains(c.Detail, "delete") {
		t.Errorf("detail = %q, want the actual journal mode (delete), not a hardcoded one", c.Detail)
	}
}

func TestCheckDatabaseFailsOnCorruption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.sqlite")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := raw.Exec("CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)"); err != nil {
		t.Fatalf("create: %v", err)
	}
	for i := 0; i < 200; i++ {
		if _, err := raw.Exec("INSERT INTO t (v) VALUES (?)", strings.Repeat("x", 200)); err != nil {
			t.Fatalf("insert: %v", err)
		}
	}
	raw.Close()

	// Flip the btree page header: the file still opens, but quick_check must
	// notice the malformed page instead of being ignored.
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open corrupt target: %v", err)
	}
	if _, err := f.WriteAt([]byte{0xff, 0xff, 0xff, 0xff}, 4096); err != nil {
		t.Fatalf("corrupt page: %v", err)
	}
	f.Close()

	raw, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer raw.Close()
	status, detail, _ := checkDatabase(context.Background(), raw)
	if status != "fail" || !strings.Contains(detail, "integrity check") {
		t.Fatalf("status = %q, detail = %q; corruption must not report pass", status, detail)
	}
}
