package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// Provider rotation prefers pools with no member that failed a live request in
// the cooldown window: a dead egress is skipped on the very next request
// instead of waiting for the health sweep.
func TestResolveProviderProxyPoolID_SkipsPoolWithRecentFailure(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)

	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS settings (id INTEGER PRIMARY KEY, data TEXT);`); err != nil {
		t.Fatalf("create settings: %v", err)
	}
	repo := db.NewRepo(database)
	mk := func(name, url string) string {
		pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: name, ProxyURL: url, Type: "http"})
		if err != nil {
			t.Fatalf("insert pool %s: %v", name, err)
		}
		return pool["id"].(string)
	}
	idA := mk("pool-a", "http://172.17.0.1:8001")
	idB := mk("pool-b", "http://172.17.0.1:8002")

	settingsJSON := `{"providerStrategies": {"opencode": {"rotateStrategy": "round-robin"}}}`
	if _, err := database.Exec(`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`, settingsJSON); err != nil {
		t.Fatalf("insert settings: %v", err)
	}
	h := NewChatHandler(repo)

	first := h.ResolveProviderProxyPoolID("opencode")
	second := h.ResolveProviderProxyPoolID("opencode")
	if first == second {
		t.Fatalf("baseline rotation repeated %s, want alternation", first)
	}

	// Mark pool A's member as failed by a live request; callers must stick to B.
	markPoolURLFailed(idA, "http://172.17.0.1:8001")
	if !poolHasRecentFailure(idA) {
		t.Fatal("poolHasRecentFailure = false for a pool whose member just failed")
	}
	if poolHasRecentFailure(idB) {
		t.Fatal("poolHasRecentFailure = true for the healthy pool")
	}
	for i := 0; i < 4; i++ {
		if got := h.ResolveProviderProxyPoolID("opencode"); got != idB {
			t.Fatalf("call %d: got %s, want fresh pool %s while pool A is in its failure cooldown", i, got, idB)
		}
	}
}
