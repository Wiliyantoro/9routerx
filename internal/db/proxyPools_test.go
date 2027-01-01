// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"database/sql"
	json "encoding/json/v2"
	"testing"
)

// proxyPoolsTable creates the dashboard-owned proxyPools table in a test DB.
func proxyPoolsTable(t *testing.T, database *sql.DB) {
	t.Helper()
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY,
		isActive INTEGER DEFAULT 1,
		testStatus TEXT,
		data TEXT NOT NULL,
		createdAt TEXT NOT NULL,
		updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
}

// TestInsertProxyPool_DataShape verifies InsertProxyPool writes the proxyPools
// row with the same data JSON shape and values the Next.js dashboard stores, so
// the shared DB stays compatible.
func TestInsertProxyPool_DataShape(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY,
		isActive INTEGER DEFAULT 1,
		testStatus TEXT,
		data TEXT NOT NULL,
		createdAt TEXT NOT NULL,
		updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("failed to create proxyPools table: %v", err)
	}

	repo := NewRepo(db)
	pool, err := repo.InsertProxyPool(ProxyPoolData{
		Name: "relay-x", ProxyURL: "https://relay-x.example.com", NoProxy: "", Type: "vercel", StrictProxy: false,
	})
	if err != nil {
		t.Fatalf("InsertProxyPool failed: %v", err)
	}
	if pool["id"].(string) == "" {
		t.Fatal("expected non-empty generated id")
	}
	if pool["isActive"] != true {
		t.Errorf("expected isActive=true, got %v", pool["isActive"])
	}

	var row struct {
		IsActive   int
		TestStatus string
		Data       string
		CreatedAt  string
		UpdatedAt  string
	}
	err = db.QueryRow(`SELECT isActive, testStatus, data, createdAt, updatedAt FROM proxyPools WHERE id = ?`, pool["id"]).
		Scan(&row.IsActive, &row.TestStatus, &row.Data, &row.CreatedAt, &row.UpdatedAt)
	if err != nil {
		t.Fatalf("read back row: %v", err)
	}
	if row.IsActive != 1 {
		t.Errorf("expected isActive column 1, got %d", row.IsActive)
	}
	if row.TestStatus != "unknown" {
		t.Errorf("expected testStatus 'unknown', got %q", row.TestStatus)
	}
	if row.CreatedAt != row.UpdatedAt {
		t.Errorf("expected createdAt == updatedAt, got %q vs %q", row.CreatedAt, row.UpdatedAt)
	}

	// Parse the stored data JSON and assert it matches Next's createProxyPool shape.
	var data map[string]any
	if err := json.Unmarshal([]byte(row.Data), &data); err != nil {
		t.Fatalf("parse stored data: %v", err)
	}
	want := map[string]any{
		"name":         "relay-x",
		"proxyUrl":     "https://relay-x.example.com",
		"noProxy":      "",
		"type":         "vercel",
		"strictProxy":  false,
		"lastTestedAt": nil,
		"lastError":    nil,
	}
	if len(data) != len(want) {
		t.Fatalf("expected %d keys in data, got %d: %v", len(want), len(data), data)
	}
	for k, v := range want {
		if got, ok := data[k]; !ok || got != v {
			t.Errorf("data[%q] = %v (present=%v), want %v", k, got, ok, v)
		}
	}
}

func TestGetProxyPool_SingleProxyUrl_AndMetadata(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY,
		data TEXT,
		isActive INTEGER DEFAULT 1,
		testStatus TEXT,
		createdAt TEXT,
		updatedAt TEXT
	);`); err != nil {
		t.Fatalf("create table: %v", err)
	}

	repo := NewRepo(db)

	// Single proxyUrl string (Next.js format)
	poolData := `{"name":"relay-pool","proxyUrl":"https://relay.example.com","type":"vercel","noProxy":"localhost,*.internal","strictProxy":true}`
	if _, err := db.Exec(`INSERT INTO proxyPools (id, data, isActive) VALUES (?, ?, ?)`, "pool-single", poolData, 1); err != nil {
		t.Fatalf("insert: %v", err)
	}

	pool, err := repo.GetProxyPool("pool-single")
	if err != nil {
		t.Fatalf("GetProxyPool failed: %v", err)
	}
	if pool == nil {
		t.Fatal("expected pool, got nil")
	}
	if len(pool.URLs) != 1 || pool.URLs[0] != "https://relay.example.com" {
		t.Errorf("expected URLs [https://relay.example.com], got %v", pool.URLs)
	}
	if pool.Type != "vercel" {
		t.Errorf("expected Type vercel, got %s", pool.Type)
	}
	if pool.NoProxy != "localhost,*.internal" {
		t.Errorf("expected NoProxy localhost,*.internal, got %s", pool.NoProxy)
	}
	if !pool.StrictProxy {
		t.Errorf("expected StrictProxy true, got %v", pool.StrictProxy)
	}
	if next := pool.NextURL(); next != "https://relay.example.com" {
		t.Errorf("expected NextURL https://relay.example.com, got %s", next)
	}
}

// A relay URL pasted into a pool declared "http" must still read as a relay, or
// the request path dials it with http.ProxyURL and answers "malformed HTTP
// status code" — the failure the predicate exists to prevent.
func TestProxyPool_IsEdgeRelay(t *testing.T) {
	tests := []struct {
		name string
		pool *ProxyPool
		want bool
	}{
		{name: "nil", pool: nil, want: false},
		{name: "declared vercel", pool: &ProxyPool{Type: "vercel", URLs: []string{"https://x.example.com"}}, want: true},
		{name: "declared cloudflare", pool: &ProxyPool{Type: "cloudflare", URLs: []string{"https://x.example.com"}}, want: true},
		{name: "declared deno", pool: &ProxyPool{Type: "deno", URLs: []string{"https://x.example.com"}}, want: true},
		{name: "declared netlify", pool: &ProxyPool{Type: "netlify", URLs: []string{"https://x.example.com"}}, want: true},
		{name: "http typed but vercel host", pool: &ProxyPool{Type: "http", URLs: []string{"https://relay-deploy.vercel.app"}}, want: true},
		{name: "http typed but workers host", pool: &ProxyPool{Type: "http", URLs: []string{"https://relay.user.workers.dev"}}, want: true},
		{name: "untyped deno host", pool: &ProxyPool{Type: "", URLs: []string{"https://relay.deno.dev"}}, want: true},
		{name: "netlify function path", pool: &ProxyPool{Type: "http", URLs: []string{"https://site.example.com/.netlify/functions/relay"}}, want: true},
		{name: "http typed real proxy stays a proxy", pool: &ProxyPool{Type: "http", URLs: []string{"http://user:pass@proxy.example.com:8080"}}, want: false},
		{name: "http typed loopback stays a proxy", pool: &ProxyPool{Type: "http", URLs: []string{"http://127.0.0.1:8888"}}, want: false},
		{name: "socks5 is not inferred as relay", pool: &ProxyPool{Type: "socks5", URLs: []string{"https://relay.vercel.app"}}, want: false},
		{name: "lookalike host is not a relay", pool: &ProxyPool{Type: "http", URLs: []string{"https://vercel.app.evil.com"}}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.pool.IsEdgeRelay(); got != tt.want {
				t.Errorf("IsEdgeRelay() = %v, want %v", got, tt.want)
			}
		})
	}
}

// A pool row changed by another writer (the dashboard shares the database) must
// be visible on the next read. Caching the parsed object hid it until restart.
func TestGetProxyPool_ReadsFreshRow(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	proxyPoolsTable(t, database)
	repo := NewRepo(database)

	pool, err := repo.InsertProxyPool(ProxyPoolData{Name: "p", ProxyURL: "http://a:8080", Type: "http"})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	id := pool["id"].(string)
	if _, err := repo.GetProxyPool(id); err != nil {
		t.Fatalf("first read: %v", err)
	}

	if _, err := database.Exec(`UPDATE proxyPools SET data = ? WHERE id = ?`,
		`{"name":"p","urls":["http://b:8080"],"type":"http"}`, id); err != nil {
		t.Fatalf("external update: %v", err)
	}

	got, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("second read: %v", err)
	}
	if len(got.URLs) != 1 || got.URLs[0] != "http://b:8080" {
		t.Fatalf("second read URLs = %v, want the externally written [http://b:8080]", got.URLs)
	}
}

// The pool value belongs to one database. Cached package-wide by id alone, a
// Repo over a second database answered with the first one's pool.
func TestGetProxyPool_IsScopedToItsDatabase(t *testing.T) {
	first, cleanupFirst := setupTestDB(t)
	defer cleanupFirst()
	second, cleanupSecond := setupTestDB(t)
	defer cleanupSecond()
	for _, d := range []*sql.DB{first, second} {
		proxyPoolsTable(t, d)
	}
	for d, u := range map[*sql.DB]string{first: "http://a:8080", second: "http://b:8080"} {
		if _, err := d.Exec(`INSERT INTO proxyPools (id, data, isActive, createdAt, updatedAt) VALUES (?, ?, 1, ?, ?)`,
			"shared", `{"name":"p","urls":["`+u+`"],"type":"http"}`, "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"); err != nil {
			t.Fatalf("insert %s: %v", u, err)
		}
	}

	if got, err := NewRepo(first).GetProxyPool("shared"); err != nil || got.URLs[0] != "http://a:8080" {
		t.Fatalf("first db = %v, %v; want http://a:8080", got, err)
	}
	got, err := NewRepo(second).GetProxyPool("shared")
	if err != nil {
		t.Fatalf("second db: %v", err)
	}
	if len(got.URLs) != 1 || got.URLs[0] != "http://b:8080" {
		t.Fatalf("second db URLs = %v, want [http://b:8080] from its own row", got.URLs)
	}
}

// Reading fresh rows must not reset round-robin: the cursor is shared per pool,
// not carried by the cached object.
func TestGetProxyPool_KeepsRotationAcrossReads(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	proxyPoolsTable(t, database)
	repo := NewRepo(database)

	pool, err := repo.InsertProxyPool(ProxyPoolData{Name: "p", ProxyURL: "http://a:8080", Type: "http"})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	id := pool["id"].(string)
	if err := repo.UpdateProxyPool(id, map[string]any{"urls": []string{"http://a:8080", "http://b:8080", "http://c:8080"}}); err != nil {
		t.Fatalf("set urls: %v", err)
	}

	seen := map[string]int{}
	for range 6 {
		p, err := repo.GetProxyPool(id)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		seen[p.NextURL()]++
	}
	for _, u := range []string{"http://a:8080", "http://b:8080", "http://c:8080"} {
		if seen[u] != 2 {
			t.Fatalf("rotation = %v, want each url twice", seen)
		}
	}
}

// testStatus is nullable in the shared schema; updating a pool whose status was
// never probed must not fail on the NULL scan.
func TestUpdateProxyPoolAcceptsNullTestStatus(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	proxyPoolsTable(t, database)
	repo := NewRepo(database)

	pool, err := repo.InsertProxyPool(ProxyPoolData{Name: "p", ProxyURL: "http://a:8080", Type: "http"})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	id := pool["id"].(string)
	if _, err := database.Exec(`UPDATE proxyPools SET testStatus = NULL WHERE id = ?`, id); err != nil {
		t.Fatalf("null status: %v", err)
	}
	if err := repo.UpdateProxyPool(id, map[string]any{"name": "renamed"}); err != nil {
		t.Fatalf("update with NULL testStatus: %v", err)
	}
	got, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got.Name != "renamed" || got.TestStatus != "" {
		t.Fatalf("pool = %+v, want renamed with empty status", got)
	}
}

// The dashboard reads a fresh pool row per probe; its cursor must survive that
// read like the production cursor does, or every probe tests the first URL.
func TestGetProxyPool_ProbeCursorSurvivesReads(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	proxyPoolsTable(t, database)
	repo := NewRepo(database)

	pool, err := repo.InsertProxyPool(ProxyPoolData{Name: "p", ProxyURL: "http://a:8080", Type: "http"})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	id := pool["id"].(string)
	if err := repo.UpdateProxyPool(id, map[string]any{"urls": []string{"http://a:8080", "http://b:8080"}}); err != nil {
		t.Fatalf("set urls: %v", err)
	}

	first, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := first.NextProbeURL(); got != "http://a:8080" {
		t.Fatalf("first probe = %q, want http://a:8080", got)
	}
	second, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got := second.NextProbeURL(); got == "http://a:8080" {
		t.Fatalf("probe cursor reset across reads: got %q again", got)
	}
}

// The registry key must identify the database by weak identity: two keys built
// from the same handle are equal (so rotation and deletion agree), yet the key
// does not own the handle.
func TestPoolRotationKeyUsesWeakDBIdentity(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()

	k1 := newPoolRotationKey(database, "pool-1")
	k2 := newPoolRotationKey(database, "pool-1")
	if k1 != k2 {
		t.Fatal("keys for the same database and pool differ")
	}
	if k1.db.Value() != database {
		t.Fatal("key lost the database while it is still alive")
	}
	proxyPoolRotations.Store(k1, new(poolRotation))
	defer proxyPoolRotations.Delete(k1)
	proxyPoolRotations.Delete(k2)
	if _, ok := proxyPoolRotations.Load(k1); ok {
		t.Fatal("deleting a key built from the same handle left the entry behind")
	}
}

func TestUpdateProxyPoolClearsRelaySecretOnEgressChange(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	proxyPoolsTable(t, database)
	repo := NewRepo(database)

	pool, err := repo.InsertProxyPool(ProxyPoolData{
		Name: "relay-a", ProxyURL: "https://a.example/relay", Type: "cloudflare",
		RelaySecret: "secret-a", AllowedHosts: []string{"api.a.example"},
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	id := pool["id"].(string)

	// Saving the same URL (the dashboard always sends it) keeps the secret.
	if err := repo.UpdateProxyPool(id, map[string]any{"proxyUrl": "https://a.example/relay", "name": "renamed"}); err != nil {
		t.Fatalf("same-url update: %v", err)
	}
	got, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if got.RelaySecret != "secret-a" || len(got.AllowedHosts) != 1 {
		t.Fatalf("same-url update dropped relay binding: secret=%q hosts=%v", got.RelaySecret, got.AllowedHosts)
	}

	// Moving the pool to another relay endpoint must not send the old secret.
	if err := repo.UpdateProxyPool(id, map[string]any{"proxyUrl": "https://b.example/relay"}); err != nil {
		t.Fatalf("change-url update: %v", err)
	}
	got, _ = repo.GetProxyPool(id)
	if got.RelaySecret != "" || len(got.AllowedHosts) != 0 {
		t.Fatalf("stale relay binding survived URL change: secret=%q hosts=%v", got.RelaySecret, got.AllowedHosts)
	}

	// An explicit replacement in the same update is allowed.
	if err := repo.UpdateProxyPool(id, map[string]any{
		"proxyUrl": "https://c.example/relay", "relaySecret": "secret-c", "allowedHosts": []string{"api.c.example"},
	}); err != nil {
		t.Fatalf("replacement update: %v", err)
	}
	got, _ = repo.GetProxyPool(id)
	if got.RelaySecret != "secret-c" || len(got.AllowedHosts) != 1 {
		t.Fatalf("replacement not applied: secret=%q hosts=%v", got.RelaySecret, got.AllowedHosts)
	}
}
