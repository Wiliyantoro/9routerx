// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"errors"
	"testing"
)

// usageCount reads the stored usedCount/lastUsedAt straight from the table,
// bypassing GetApiKeys (which drains pending increments itself).
func usageCount(t *testing.T, r *Repo, id string) (int, string) {
	t.Helper()
	var used int
	var lastUsed string
	if err := r.db.QueryRow(`SELECT usedCount, COALESCE(lastUsedAt, '') FROM apiKeys WHERE id = ?`, id).Scan(&used, &lastUsed); err != nil {
		t.Fatalf("read apiKeys usage: %v", err)
	}
	return used, lastUsed
}

// TestRecordApiKeyUsageBatchesWithinInterval pins the F2 contract: the request
// path only accumulates (no SQLite write, no flush on the first record) and one
// explicit flush writes the summed count and the newest timestamp. The
// background ticker in internal/app/server.go calls the flush every second.
func TestRecordApiKeyUsageBatchesWithinInterval(t *testing.T) {
	r := openEphemeralSchemaDB(t)
	if err := r.CreateApiKey("usage-key", "sk-usage", "Usage", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}

	for i := 0; i < 5; i++ {
		if err := r.RecordApiKeyUsage("usage-key"); err != nil {
			t.Fatalf("RecordApiKeyUsage(%d): %v", i, err)
		}
	}
	if used, _ := usageCount(t, r, "usage-key"); used != 0 {
		t.Fatalf("after records usedCount = %d, want 0 (request path must not flush)", used)
	}

	if err := r.FlushApiKeyUsage(); err != nil {
		t.Fatalf("FlushApiKeyUsage: %v", err)
	}
	if used, lastUsed := usageCount(t, r, "usage-key"); used != 5 || lastUsed == "" {
		t.Fatalf("after flush = (%d, %q), want (5, a timestamp)", used, lastUsed)
	}

	// A second flush with nothing pending is a no-op, not a double count.
	if err := r.FlushApiKeyUsage(); err != nil {
		t.Fatalf("second FlushApiKeyUsage: %v", err)
	}
	if used, _ := usageCount(t, r, "usage-key"); used != 5 {
		t.Fatalf("after empty flush usedCount = %d, want 5", used)
	}
}

// TestGetApiKeysDrainsPendingUsage pins the read hook: the dashboard list
// flushes the in-memory increments before it reads the rows.
func TestGetApiKeysDrainsPendingUsage(t *testing.T) {
	r := openEphemeralSchemaDB(t)
	if err := r.CreateApiKey("drain-key", "sk-drain", "Drain", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := r.RecordApiKeyUsage("drain-key"); err != nil {
		t.Fatalf("first RecordApiKeyUsage: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := r.RecordApiKeyUsage("drain-key"); err != nil {
			t.Fatalf("RecordApiKeyUsage(%d): %v", i, err)
		}
	}

	keys, err := r.GetApiKeys()
	if err != nil {
		t.Fatalf("GetApiKeys: %v", err)
	}
	for _, k := range keys {
		if k.ID != "drain-key" {
			continue
		}
		if k.UsedCount == nil || *k.UsedCount != 3 {
			t.Fatalf("UsedCount = %v, want 3", k.UsedCount)
		}
		if k.LastUsedAt == nil || *k.LastUsedAt == "" {
			t.Fatal("LastUsedAt is empty after GetApiKeys")
		}
		return
	}
	t.Fatal("drain-key not returned by GetApiKeys")
}

// TestRecordApiKeyUsageNilSafe pins the no-op paths: a nil repo or empty key
// must not panic or touch the database.
func TestRecordApiKeyUsageNilSafe(t *testing.T) {
	var r *Repo
	if err := r.RecordApiKeyUsage("x"); err != nil {
		t.Fatalf("nil repo RecordApiKeyUsage: %v", err)
	}
	if err := r.FlushApiKeyUsage(); err != nil {
		t.Fatalf("nil repo FlushApiKeyUsage: %v", err)
	}
	repo := openEphemeralSchemaDB(t)
	if err := repo.RecordApiKeyUsage(""); err != nil {
		t.Fatalf("empty key RecordApiKeyUsage: %v", err)
	}
}

// TestFlushApiKeyUsageContextPreservesPendingOnCancel pins the shutdown
// contract: a canceled flush must stop writing and hand every unwritten delta
// back to the pending batch for the final drain.
func TestFlushApiKeyUsageContextPreservesPendingOnCancel(t *testing.T) {
	r := openEphemeralSchemaDB(t)
	if err := r.CreateApiKey("cancel-key", "sk-cancel", "Cancel", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := r.RecordApiKeyUsage("cancel-key"); err != nil {
		t.Fatalf("RecordApiKeyUsage: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.FlushApiKeyUsageContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled flush error = %v, want context.Canceled", err)
	}
	if used, _ := usageCount(t, r, "cancel-key"); used != 0 {
		t.Fatalf("after canceled flush usedCount = %d, want 0", used)
	}

	if err := r.FlushApiKeyUsage(); err != nil {
		t.Fatalf("final FlushApiKeyUsage: %v", err)
	}
	if used, _ := usageCount(t, r, "cancel-key"); used != 1 {
		t.Fatalf("after final flush usedCount = %d, want 1", used)
	}
}
