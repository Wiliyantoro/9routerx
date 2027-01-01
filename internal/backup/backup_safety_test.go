// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package backup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
)

// F-08: two backups in the same second no longer collide (the nanosecond
// suffix keeps the names unique).
func TestCreateBackupUniqueNamesSameSecond(t *testing.T) {
	repo := setupBackupTestRepo(t)
	dir := t.TempDir()
	ctx := context.Background()
	if err := repo.SetAutoBackupConfig(ctx, db.AutoBackupConfig{
		IntervalHours: 24, Enabled: true, Retention: 5, Destination: dir,
	}); err != nil {
		t.Fatalf("SetAutoBackupConfig: %v", err)
	}
	bm := NewManager(repo)
	fixed := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	bm.SetClock(func() time.Time { return fixed })
	for i := 0; i < 2; i++ {
		if _, err := bm.CreateBackup(ctx, func(context.Context) ([]byte, error) {
			return []byte(`{"apiKeys":[]}`), nil
		}); err != nil {
			t.Fatalf("CreateBackup %d: %v", i, err)
		}
	}
	items, err := bm.ListBackups(dir)
	if err != nil {
		t.Fatalf("ListBackups: %v", err)
	}
	if len(items) != 4 {
		t.Fatalf("items = %d, want 4 (two unique sqlite+json pairs)", len(items))
	}
}

// F-08: a JSON exporter failure is a "partial" status with the error attached,
// not a clean success with an empty JSON path.
func TestCreateBackupJSONFailureIsPartial(t *testing.T) {
	repo := setupBackupTestRepo(t)
	dir := t.TempDir()
	ctx := context.Background()
	if err := repo.SetAutoBackupConfig(ctx, db.AutoBackupConfig{
		IntervalHours: 24, Enabled: true, Retention: 5, Destination: dir,
	}); err != nil {
		t.Fatalf("SetAutoBackupConfig: %v", err)
	}
	bm := NewManager(repo)
	res, err := bm.CreateBackup(ctx, func(context.Context) ([]byte, error) {
		return nil, errors.New("boom")
	})
	if err != nil {
		t.Fatalf("sqlite backup should still succeed: %v", err)
	}
	if res.SQLitePath == "" || res.JSONPath != "" {
		t.Fatalf("result = %+v, want SQLitePath set and JSONPath empty", res)
	}
	st, err := repo.GetAutoBackupStatus(ctx)
	if err != nil {
		t.Fatalf("GetAutoBackupStatus: %v", err)
	}
	if st.LastStatus != "partial" || !strings.Contains(st.LastError, "boom") {
		t.Fatalf("status = %+v, want partial with the json error", st)
	}
	if st.LastSuccessAt == "" || st.LastAttemptAt == "" {
		t.Fatalf("timestamps = %+v, want both attempt and success recorded", st)
	}
}

// F-08: a failed attempt records only LastAttemptAt, so the next tick retries
// instead of waiting a full interval from the failure.
func TestTickRetriesAfterFailedAttempt(t *testing.T) {
	repo := setupBackupTestRepo(t)
	dir := t.TempDir()
	ctx := context.Background()
	if err := repo.SetAutoBackupConfig(ctx, db.AutoBackupConfig{
		IntervalHours: 24, Enabled: true, Retention: 5, Destination: dir,
	}); err != nil {
		t.Fatalf("SetAutoBackupConfig: %v", err)
	}
	bm := NewManager(repo)
	base := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	bm.SetClock(func() time.Time { return base })
	if err := repo.SetAutoBackupStatus(ctx, db.AutoBackupStatus{
		LastAttemptAt: base.Add(-time.Hour).Format(time.RFC3339),
		LastStatus:    "error",
		LastError:     "disk full",
	}); err != nil {
		t.Fatalf("seed status: %v", err)
	}
	bm.tick(func(context.Context) ([]byte, error) { return []byte(`{}`), nil })
	items, _ := bm.ListBackups(dir)
	if len(items) == 0 {
		t.Fatal("tick did not retry after a failed attempt")
	}
}

// F-08: IntervalHours below one hour is refused at the write instead of being
// silently replaced.
func TestSetAutoBackupConfigRejectsIntervalBelowOneHour(t *testing.T) {
	repo := setupBackupTestRepo(t)
	if err := repo.SetAutoBackupConfig(context.Background(), db.AutoBackupConfig{Enabled: true, IntervalHours: 0}); err == nil {
		t.Fatal("IntervalHours 0 must be refused")
	}
}

func TestCreateBackupRestrictsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose Unix file modes")
	}
	repo := setupBackupTestRepo(t)
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil {
		t.Fatalf("chmod dir: %v", err)
	}
	ctx := context.Background()
	if err := repo.SetAutoBackupConfig(ctx, db.AutoBackupConfig{
		IntervalHours: 24, Enabled: true, Retention: 5, Destination: dir,
	}); err != nil {
		t.Fatalf("SetAutoBackupConfig: %v", err)
	}
	bm := NewManager(repo)
	res, err := bm.CreateBackup(ctx, func(context.Context) ([]byte, error) {
		return []byte(`{"apiKeys":[]}`), nil
	})
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if di, statErr := os.Stat(dir); statErr != nil {
		t.Fatalf("stat backup dir: %v", statErr)
	} else if got := di.Mode().Perm(); got != 0755 {
		t.Fatalf("backup dir mode changed to %04o; CreateBackup must not chmod it", got)
	}

	for _, p := range []string{res.SQLitePath, res.JSONPath} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatalf("stat %s: %v", p, err)
		}
		if got := fi.Mode().Perm(); got != 0600 {
			t.Fatalf("%s mode = %04o, want 0600", p, got)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read backup dir: %v", err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("staging snapshot left behind: %s", e.Name())
		}
	}
}

// A failed attempt updates only the attempt fields: the last successful
// backup metadata stays, and the partial staging output is removed.
func TestCreateBackupFailurePreservesLastSuccess(t *testing.T) {
	repo := setupBackupTestRepo(t)
	dir := t.TempDir()
	ctx := context.Background()
	if err := repo.SetAutoBackupConfig(ctx, db.AutoBackupConfig{
		IntervalHours: 24, Enabled: true, Retention: 5, Destination: dir,
	}); err != nil {
		t.Fatalf("SetAutoBackupConfig: %v", err)
	}
	seed := db.AutoBackupStatus{
		LastSuccessAt:   "2026-11-04T10:00:00Z",
		LastBackupAt:    "2026-11-04T10:00:00Z",
		LastBackupFile:  "backup-old.sqlite",
		LastBackupBytes: 42,
		LastStatus:      "ok",
	}
	if err := repo.SetAutoBackupStatus(ctx, seed); err != nil {
		t.Fatalf("seed status: %v", err)
	}

	bm := NewManager(repo)
	fixed := time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	bm.SetClock(func() time.Time { return fixed })
	// A directory at the final path makes the publish rename fail after the
	// staged snapshot has been created and secured.
	target := filepath.Join(dir, fmt.Sprintf("backup-%s-%09d-1.sqlite",
		fixed.Format("2006-01-02-150405"), fixed.Nanosecond()))
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatalf("mkdir target: %v", err)
	}
	if _, err := bm.CreateBackup(ctx, func(context.Context) ([]byte, error) {
		return []byte(`{"apiKeys":[]}`), nil
	}); err == nil {
		t.Fatal("CreateBackup succeeded with an unusable target path")
	}

	st, err := repo.GetAutoBackupStatus(ctx)
	if err != nil {
		t.Fatalf("GetAutoBackupStatus: %v", err)
	}
	if st.LastSuccessAt != seed.LastSuccessAt || st.LastBackupAt != seed.LastBackupAt ||
		st.LastBackupFile != seed.LastBackupFile || st.LastBackupBytes != seed.LastBackupBytes {
		t.Fatalf("failed attempt cleared the last success: %+v", st)
	}
	if st.LastStatus != "error" || st.LastError == "" {
		t.Fatalf("status = %+v, want error with a message", st)
	}
	if _, statErr := os.Stat(target); statErr != nil {
		t.Fatalf("target path changed: %v", statErr)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".backup-staging-") {
			t.Fatalf("staging output left behind: %s", e.Name())
		}
	}
}

func TestCleanStaleStaging(t *testing.T) {
	dir := t.TempDir()
	old := time.Now().Add(-2 * staleStagingAge)
	mk := func(name string, age time.Time) string {
		p := filepath.Join(dir, name)
		if strings.HasSuffix(name, ".tmp") {
			if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
				t.Fatalf("write %s: %v", name, err)
			}
		} else if err := os.Mkdir(p, 0700); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		if err := os.Chtimes(p, age, age); err != nil {
			t.Fatalf("chtimes %s: %v", name, err)
		}
		return p
	}
	staleDir := mk(".backup-staging-old", old)
	staleTmp := mk("backup-2026-11-04-100000-000000000-1.sqlite.tmp", old)
	freshDir := mk(".backup-staging-new", time.Now())
	unrelatedFile := mk("notes.sqlite.tmp", old)
	unrelatedDir := mk("unrelated-dir", old)

	cleanStaleStaging(dir)

	for _, p := range []string{staleDir, staleTmp} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s not removed: %v", filepath.Base(p), err)
		}
	}
	for _, p := range []string{freshDir, unrelatedFile, unrelatedDir} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("%s removed, want kept: %v", filepath.Base(p), err)
		}
	}
}
