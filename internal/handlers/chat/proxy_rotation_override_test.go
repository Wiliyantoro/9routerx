package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// providerRotationFixture creates two active pools and a provider-strategy
// rotation for opencode (a NoAuth provider).
func providerRotationFixture(t *testing.T) (*ChatHandler, *db.Repo, string, string) {
	t.Helper()
	database, cleanup := setupChatTestDB(t)
	t.Cleanup(cleanup)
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
	mk := func(name string) string {
		pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: name, ProxyURL: "http://172.17.0.1:8001", Type: "http"})
		if err != nil {
			t.Fatalf("insert pool %s: %v", name, err)
		}
		return pool["id"].(string)
	}
	idA := mk("pool-a")
	idB := mk("pool-b")
	if _, err := database.Exec(`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`,
		`{"providerStrategies": {"opencode": {"rotateStrategy": "round-robin"}}}`); err != nil {
		t.Fatalf("insert settings: %v", err)
	}
	return NewChatHandler(repo), repo, idA, idB
}

// With provider round-robin selected, a per-connection proxyPoolId (left over
// from an Apply Proxy one-to-one assignment) must not lock the provider to one
// pool: every attempt rotates across the active pools.
func TestProviderRotationOverridesConnectionPoolPin(t *testing.T) {
	h, repo, idA, idB := providerRotationFixture(t)
	if err := repo.CreateProviderConnectionFull("conn-pin", "opencode", "apikey", "Pinned", nil,
		`{"proxyPoolId":"`+idA+`"}`); err != nil {
		t.Fatalf("create connection: %v", err)
	}

	var seq []string
	for i := 0; i < 4; i++ {
		conn, connData, err := h.GetBestConnection("opencode", "", nil, "")
		if err != nil || conn == nil || connData == nil {
			t.Fatalf("GetBestConnection(%d): %v", i, err)
		}
		seq = append(seq, connData.ProxyPoolID)
	}
	seen := map[string]int{}
	for i, id := range seq {
		if id != idA && id != idB {
			t.Fatalf("attempt %d: proxy pool %q is not one of the active pools", i, id)
		}
		if i > 0 && seq[i] == seq[i-1] {
			t.Fatalf("provider rotation repeated %s at attempt %d (sequence %v) — it is locked to one pool", id, i, seq)
		}
		seen[id]++
	}
	if len(seen) != 2 {
		t.Fatalf("provider rotation used %v, want both active pools", seen)
	}
}

// The multi-pool connection binding is overridden by provider rotation too:
// the provider-level round-robin draws from every active pool, not just the
// connection's list.
func TestProviderRotationOverridesConnectionMultiPoolList(t *testing.T) {
	h, repo, idA, idB := providerRotationFixture(t)
	if err := repo.CreateProviderConnectionFull("conn-multi", "opencode", "apikey", "Multi", nil,
		`{"providerSpecificData":{"proxyPoolIds":["`+idA+`"]}}`); err != nil {
		t.Fatalf("create connection: %v", err)
	}
	seen := map[string]bool{}
	for i := 0; i < 4; i++ {
		_, connData, err := h.GetBestConnection("opencode", "", nil, "")
		if err != nil || connData == nil {
			t.Fatalf("GetBestConnection(%d): %v", i, err)
		}
		if len(connData.ProxyPoolIDs) != 0 {
			t.Fatalf("multi-pool list survived provider rotation: %v", connData.ProxyPoolIDs)
		}
		seen[connData.ProxyPoolID] = true
	}
	if !seen[idA] || !seen[idB] {
		t.Fatalf("provider rotation over the multi-pool connection used %v, want both pools %s/%s", seen, idA, idB)
	}
}
