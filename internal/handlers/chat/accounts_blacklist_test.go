// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
)

// TestAccountsBlacklistTTLConfig pins the contract: 0 (default) keeps the
// old behavior, a positive value activates the override window.
func TestAccountsBlacklistTTLConfig(t *testing.T) {
	t.Cleanup(func() { SetAccountsBlacklistTTL(0) })
	SetAccountsBlacklistTTL(0)
	if accountsBlacklistTTLActive() {
		t.Error("default must be inactive")
	}
	SetAccountsBlacklistTTL(30)
	if !accountsBlacklistTTLActive() {
		t.Error("positive minutes must activate the blacklist")
	}
	until := accountsBlacklistUntil(time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC))
	want := time.Date(2026, 11, 18, 12, 30, 0, 0, time.UTC)
	if !until.Equal(want) {
		t.Errorf("blacklist until = %v, want %v (30 minutes)", until, want)
	}
}

// TestAutopruneSweepStartedOnce pins the once-guard: four construction sites
// share NewChatHandler, so without a sync.Once each would spawn its own
// process-lifetime ticker. Only the first StartKeysAutopruneSweep call may
// launch the sweep goroutine.
func TestAutopruneSweepStartedOnce(t *testing.T) {
	resetKeysAutopruneSweepForTest()
	t.Cleanup(resetKeysAutopruneSweepForTest)

	var spawns atomic.Int32
	keysAutopruneSpawn = func(fn func()) {
		spawns.Add(1)
	}

	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	h := &ChatHandler{Repo: repo}

	// First call spawns; second/third are no-ops.
	StartKeysAutopruneSweep(context.Background(), h, time.Minute)
	StartKeysAutopruneSweep(context.Background(), h, time.Minute)
	StartKeysAutopruneSweep(context.Background(), h, time.Minute)

	if got := spawns.Load(); got != 1 {
		t.Errorf("spawns = %d, want 1 (once-guard must collapse the four NewChatHandler construction sites into one sweep goroutine)", got)
	}
}
