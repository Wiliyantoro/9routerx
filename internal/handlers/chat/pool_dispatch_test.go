// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	internalproxy "github.com/yanstd888/9routerx/internal/proxy"
)

type fakePoolSource map[string]*db.ProxyPool

func (f fakePoolSource) GetProxyPool(id string) (*db.ProxyPool, error) {
	if p, ok := f[id]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("proxy pool %s: not found", id)
}

// countingProxy is an HTTP proxy that answers every request 200 and records
// how many requests it served.
type countingProxy struct {
	server *httptest.Server
	hits   atomic.Int64
}

func newCountingProxy(t *testing.T) *countingProxy {
	t.Helper()
	p := &countingProxy{}
	p.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(p.server.Close)
	return p
}

func TestPoolDispatchTransport_RoundRobinsAcrossPools(t *testing.T) {
	proxyA := newCountingProxy(t)
	proxyB := newCountingProxy(t)
	source := fakePoolSource{
		"pool-a": {ID: "pool-a", IsActive: true, Type: "http", URLs: []string{proxyA.server.URL}},
		"pool-b": {ID: "pool-b", IsActive: true, Type: "http", URLs: []string{proxyB.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-a", "pool-b"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}

	for i := 0; i < 4; i++ {
		resp, err := client.Get("http://upstream.test/v1/models")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		resp.Body.Close()
	}
	if got := proxyA.hits.Load(); got != 2 {
		t.Fatalf("pool-a hits = %d, want 2", got)
	}
	if got := proxyB.hits.Load(); got != 2 {
		t.Fatalf("pool-b hits = %d, want 2", got)
	}
}

func TestPoolDispatchTransport_InactivePoolDropsOut(t *testing.T) {
	proxyA := newCountingProxy(t)
	proxyB := newCountingProxy(t)
	source := fakePoolSource{
		"pool-a": {ID: "pool-a", IsActive: true, Type: "http", URLs: []string{proxyA.server.URL}},
		"pool-b": {ID: "pool-b", IsActive: false, Type: "http", URLs: []string{proxyB.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-a", "pool-b"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	for i := 0; i < 3; i++ {
		resp, err := client.Get("http://upstream.test/")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		resp.Body.Close()
	}
	if proxyB.hits.Load() != 0 {
		t.Fatalf("inactive pool was dialled %d times", proxyB.hits.Load())
	}
	if proxyA.hits.Load() != 3 {
		t.Fatalf("pool-a hits = %d, want 3", proxyA.hits.Load())
	}
}

func TestPoolDispatchTransport_NoneUsableIsHardError(t *testing.T) {
	source := fakePoolSource{
		"pool-a": {ID: "pool-a", IsActive: false, Type: "http", URLs: []string{"http://127.0.0.1:1"}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-a", "missing"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	if _, err := client.Get("http://upstream.test/"); err == nil {
		t.Fatal("expected an error when no assigned pool is usable")
	}
}

func TestProxyPoolIDsFromPSD_Normalizes(t *testing.T) {
	psd := map[string]any{"proxyPoolIds": []any{" a ", "b", "a", "", "__none__", "c"}}
	got := proxyPoolIDsFromPSD(psd)
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if ids := proxyPoolIDsFromPSD(map[string]any{"proxyPoolIds": "not-a-list"}); ids != nil {
		t.Fatalf("a scalar binding must be ignored, got %v", ids)
	}
	many := make([]string, 0, maxProxyPoolsPerConnection+5)
	for i := 0; i < maxProxyPoolsPerConnection+5; i++ {
		many = append(many, fmt.Sprintf("p%d", i))
	}
	if got := normalizeProxyPoolIDList(many); len(got) != maxProxyPoolsPerConnection {
		t.Fatalf("cap = %d, want %d", len(got), maxProxyPoolsPerConnection)
	}
}

func TestGetClientForConnection_MultiPoolWinsOverSingleAndIsMarked(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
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
	repo := db.NewRepo(database)
	mk := func(name string) string {
		pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: name, ProxyURL: "http://172.17.0.1:8001", Type: "http"})
		if err != nil {
			t.Fatalf("insert pool %s: %v", name, err)
		}
		return pool["id"].(string)
	}
	idA := mk("warp")
	idB := mk("warp 2")

	h := NewChatHandler(repo)
	connData := &ConnectionData{ProxyPoolID: idA, ProxyPoolIDs: []string{idB}}
	client, err := h.getClientForConnection(connData)
	if err != nil {
		t.Fatalf("multi-pool client: %v", err)
	}
	if !internalproxy.ForbidsDirectReplay(client) {
		t.Fatal("a multi-pool binding must refuse the direct replay")
	}
	if connData.ResolvedProxyPool != "1 pools" {
		t.Fatalf("egress label = %q, want %q", connData.ResolvedProxyPool, "1 pools")
	}
	again, err := h.getClientForConnection(&ConnectionData{ProxyPoolIDs: []string{idB}})
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if again != client {
		t.Fatal("the same ordered pool list must be served from the client cache")
	}
	single, err := h.getClientForConnection(&ConnectionData{ProxyPoolID: idB})
	if err != nil {
		t.Fatalf("single-pool client: %v", err)
	}
	if single == client {
		t.Fatal("multi-pool and single-pool clients must not share a cache entry")
	}
}

func TestGetClientForConnection_MultiPoolNoneUsable(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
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
	h := NewChatHandler(db.NewRepo(database))
	if _, err := h.getClientForConnection(&ConnectionData{ProxyPoolIDs: []string{"missing-1", "missing-2"}}); err == nil {
		t.Fatal("expected a hard error naming the unusable binding")
	}
}

func TestPoolDispatchTransport_ConcurrentSelectionIsUnique(t *testing.T) {
	proxyA := newCountingProxy(t)
	proxyB := newCountingProxy(t)
	source := fakePoolSource{
		"pool-a": {ID: "pool-a", IsActive: true, Type: "http", URLs: []string{proxyA.server.URL}},
		"pool-b": {ID: "pool-b", IsActive: true, Type: "http", URLs: []string{proxyB.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-a", "pool-b"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := client.Get("http://upstream.test/")
			if err == nil {
				resp.Body.Close()
			}
		}()
	}
	wg.Wait()
	if total := proxyA.hits.Load() + proxyB.hits.Load(); total != 8 {
		t.Fatalf("total hits = %d, want 8", total)
	}
}
