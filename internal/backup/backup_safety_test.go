// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package backup

import (
	"context"
	"errors"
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
