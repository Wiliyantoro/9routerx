// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"errors"
	"testing"
)

// A cancelled request must stop the pool lookup and the account bookkeeping
// instead of running them on a detached background context.
func TestContextBoundPoolAndAccountWritesRespectCancellation(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY,
		isActive INTEGER DEFAULT 1,
		testStatus TEXT DEFAULT '',
		createdAt TEXT NOT NULL,
		data TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO proxyPools (id, isActive, testStatus, createdAt, data) VALUES (?, 1, '', ?, ?)`,
		"pool-live", "2026-01-01T00:00:00Z", `{"proxyUrl":"http://127.0.0.1:8080"}`); err != nil {
		t.Fatalf("insert proxyPool: %v", err)
	}
	repo := NewRepo(database)

	if ids, ok := repo.queryActivePoolIDsContext(context.Background()); !ok || len(ids) != 1 || ids[0] != "pool-live" {
		t.Fatalf("uncancelled lookup = (%v, %v), want ([pool-live], true)", ids, ok)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := repo.GetProxyPoolContext(ctx, "pool-cancel"); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetProxyPoolContext with cancelled context = %v, want context.Canceled", err)
	}
	if err := repo.LockConnectionModelContext(ctx, "conn-1", "model-x", 60, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("LockConnectionModelContext with cancelled context = %v, want context.Canceled", err)
	}
	if ids := repo.ActivePoolIDsContext(ctx); len(ids) != 0 {
		t.Fatalf("ActivePoolIDsContext with cancelled context = %v, want no pools", ids)
	}
	if ids, ok := repo.queryActivePoolIDsContext(ctx); ok || len(ids) != 0 {
		t.Fatalf("queryActivePoolIDsContext with cancelled context = (%v, %v), want (nil, false)", ids, ok)
	}
}
