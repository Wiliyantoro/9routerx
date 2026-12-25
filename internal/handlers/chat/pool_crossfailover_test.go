package chat

import (
	"net/http"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

func poolTestRepo(t *testing.T) *db.Repo {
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
	return db.NewRepo(database)
}

// One-to-one binding to a dead pool must be replaced by another active pool
// automatically (same request), not fail the turn while healthy pools exist.
func TestPinnedPoolClientFallsBackToAnotherActivePoolWhenDead(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	repo := poolTestRepo(t)
	deadURL := "http://127.0.0.1:1"
	dead, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "dead", ProxyURL: deadURL, Type: "http"})
	if err != nil {
		t.Fatalf("insert dead pool: %v", err)
	}
	alive := newCountingProxy(t)
	if _, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "alive", ProxyURL: alive.server.URL, Type: "http"}); err != nil {
		t.Fatalf("insert alive pool: %v", err)
	}
	h := &ChatHandler{Client: &http.Client{}, Repo: repo}
	client, err := h.GetClientForConnection(&ConnectionData{ProxyPoolID: dead["id"].(string)})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	resp, err := client.Get("http://upstream.test/v1/models")
	if err != nil {
		t.Fatalf("request through a dead pinned pool failed instead of falling back: %v", err)
	}
	_ = resp.Body.Close()
	if got := alive.hits.Load(); got != 1 {
		t.Fatalf("alive pool hits = %d, want 1 (dead pinned pool replaced)", got)
	}
	if !poolURLRecentlyFailed(dead["id"].(string), deadURL) {
		t.Fatal("dead pool URL was not recorded as failed")
	}
}

// A healthy pinned pool keeps serving its own members — the cross-pool
// fallback only kicks in when the bound pool is dead.
func TestPinnedHealthyPoolStaysOnItsOwnPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	repo := poolTestRepo(t)
	primary := newCountingProxy(t)
	other := newCountingProxy(t)
	p, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "primary", ProxyURL: primary.server.URL, Type: "http"})
	if err != nil {
		t.Fatalf("insert primary: %v", err)
	}
	if _, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "other", ProxyURL: other.server.URL, Type: "http"}); err != nil {
		t.Fatalf("insert other: %v", err)
	}
	h := &ChatHandler{Client: &http.Client{}, Repo: repo}
	client, err := h.GetClientForConnection(&ConnectionData{ProxyPoolID: p["id"].(string)})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	for i := 0; i < 2; i++ {
		resp, rerr := client.Get("http://upstream.test/v1/models")
		if rerr != nil {
			t.Fatalf("request %d: %v", i, rerr)
		}
		_ = resp.Body.Close()
	}
	if got := primary.hits.Load(); got != 2 {
		t.Fatalf("primary hits = %d, want 2", got)
	}
	if got := other.hits.Load(); got != 0 {
		t.Fatalf("fallback pool hits = %d, want 0 while the pinned pool is healthy", got)
	}
}

// A rotated turn that lands on a dead pool must complete through a healthy
// active pool in the same request (round-robin + dead auto-replace).
func TestProviderRotationDeadTurnFailsOverToHealthyPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	repo := poolTestRepo(t)
	alive := newCountingProxy(t)
	dead, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "dead-a", ProxyURL: "http://127.0.0.1:1", Type: "http"})
	if err != nil {
		t.Fatalf("insert dead pool: %v", err)
	}
	live, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "live-b", ProxyURL: alive.server.URL, Type: "http"})
	if err != nil {
		t.Fatalf("insert live pool: %v", err)
	}
	if _, err := repo.RawDB().Exec(`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`,
		`{"providerStrategies": {"opencode": {"rotateStrategy": "round-robin"}}}`); err != nil {
		t.Fatalf("insert settings: %v", err)
	}
	h := NewChatHandler(repo)

	// Find the rotated pool for the first turn; force the dead pool as the
	// bound egress so this request starts on the dead turn.
	first := h.ResolveProviderProxyPoolID("opencode")
	if first != dead["id"].(string) && first != live["id"].(string) {
		t.Fatalf("unexpected rotation pick %q", first)
	}
	connData := &ConnectionData{ProxyPoolID: dead["id"].(string)}
	client, err := h.GetClientForConnection(connData)
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	resp, err := client.Get("http://upstream.test/v1/models")
	if err != nil {
		t.Fatalf("request on the dead rotation turn failed instead of falling back: %v", err)
	}
	_ = resp.Body.Close()
	if got := alive.hits.Load(); got != 1 {
		t.Fatalf("healthy pool hits = %d, want 1", got)
	}
	// Next rotation turn must skip the dead pool (cooldown preference).
	for i := 0; i < 3; i++ {
		if got := h.ResolveProviderProxyPoolID("opencode"); got != live["id"].(string) {
			t.Fatalf("rotation call %d picked %q, want the healthy pool %q", i, got, live["id"])
		}
	}
}
