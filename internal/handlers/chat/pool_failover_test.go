package chat

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
)

type stubRoundTripper struct {
	ok      bool
	calls   *int
	lastURL *string
	resp    *http.Response
}

func (s *stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if s.calls != nil {
		*s.calls++
	}
	if s.lastURL != nil {
		*s.lastURL = req.URL.String()
	}
	if !s.ok {
		return nil, io.ErrUnexpectedEOF
	}
	resp := s.resp
	if resp == nil {
		resp = &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}
	}
	return resp, nil
}

func newProbeRequest(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://upstream.invalid/probe", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return req
}

// trackingBody records whether its owner closed it. A RoundTripper that
// returns before handing the request to a real transport must close it itself.
type trackingBody struct{ closed bool }

func (b *trackingBody) Read([]byte) (int, error) { return 0, io.EOF }
func (b *trackingBody) Close() error             { b.closed = true; return nil }

// A pool member that refuses the connection must fail over to the next member
// instead of failing the request; the dead URL is remembered so the next
// request starts on a live member.
func TestRoundTripWithPoolFailoverUsesNextMember(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	dead := "http://127.0.0.1:1"
	alive := "http://127.0.0.1:2"
	calls := 0
	resp, err := roundTripWithPoolFailover(newProbeRequest(t), "pool-1", []string{dead, alive}, func(u string) http.RoundTripper {
		if u == dead {
			return &stubRoundTripper{ok: false, calls: &calls}
		}
		return &stubRoundTripper{ok: true, calls: &calls}
	})
	if err != nil {
		t.Fatalf("failover round trip: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if calls != 2 {
		t.Fatalf("attempts = %d, want 2 (dead + alive)", calls)
	}
	if !poolURLRecentlyFailed("pool-1", dead) {
		t.Fatal("dead member was not remembered as failed")
	}
	// The next request puts the live member first.
	ordered := orderPoolCandidates("pool-1", dead, []string{dead, alive})
	if len(ordered) == 0 || ordered[0] != alive {
		t.Fatalf("candidates = %v, want %s first (dead member skipped)", ordered, alive)
	}
}

// A cancelled or expired request must not poison the pool runtime blacklist:
// every member would otherwise be marked failed for the whole cooldown window.
func TestRoundTripWithPoolFailoverDoesNotMarkCancelledRequest(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := &trackingBody{}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://upstream.invalid/probe", body)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	calls := 0
	_, err = roundTripWithPoolFailover(req, "pool-cancel", []string{"http://a", "http://b"}, func(string) http.RoundTripper {
		return &stubRoundTripper{ok: false, calls: &calls}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if !body.closed {
		t.Fatal("request body was not closed when the request was cancelled before any attempt")
	}
	if calls != 0 {
		t.Fatalf("transport attempts = %d, want 0 for an already-cancelled request", calls)
	}
	for _, u := range []string{"http://a", "http://b"} {
		if poolURLRecentlyFailed("pool-cancel", u) {
			t.Fatalf("member %s was marked failed after a cancelled request", u)
		}
	}
}

// A body that cannot be replayed (no GetBody) is tried once: failover must not
// send a half-consumed stream to another member.
func TestRoundTripWithPoolFailoverDoesNotReplayNonReplayableBody(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	calls := 0
	req, err := http.NewRequest(http.MethodPost, "http://upstream.invalid/v1/chat", io.NopCloser(strings.NewReader("payload")))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if req.GetBody != nil {
		t.Fatal("fixture unexpectedly has GetBody")
	}
	if _, err := roundTripWithPoolFailover(req, "pool-2", []string{"http://a", "http://b"}, func(string) http.RoundTripper {
		return &stubRoundTripper{ok: false, calls: &calls}
	}); err == nil {
		t.Fatal("round trip succeeded, want the transport error")
	}
	if calls != 1 {
		t.Fatalf("attempts = %d, want 1 (non-replayable body)", calls)
	}
}

// A replayable body (GetBody set) fails over with a fresh body.
func TestRoundTripWithPoolFailoverReplaysReplayableBody(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	calls := 0
	req, err := http.NewRequest(http.MethodPost, "http://upstream.invalid/v1/chat", strings.NewReader("payload"))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if req.GetBody == nil {
		t.Fatal("strings.Reader request should carry GetBody")
	}
	resp, err := roundTripWithPoolFailover(req, "pool-3", []string{"http://a", "http://b"}, func(u string) http.RoundTripper {
		return &stubRoundTripper{ok: u == "http://b", calls: &calls}
	})
	if err != nil {
		t.Fatalf("failover round trip: %v", err)
	}
	_ = resp.Body.Close()
	if calls != 2 {
		t.Fatalf("attempts = %d, want 2", calls)
	}
}

func TestOrderPoolCandidatesKeepsFirstAndMovesFailedLast(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	usable := []string{"http://a", "http://b", "http://c"}
	markPoolURLFailed("pool-4", "http://b")
	ordered := orderPoolCandidates("pool-4", "http://a", usable)
	want := []string{"http://a", "http://c", "http://b"}
	if len(ordered) != len(want) {
		t.Fatalf("ordered = %v, want %v", ordered, want)
	}
	for i := range want {
		if ordered[i] != want[i] {
			t.Fatalf("ordered = %v, want %v", ordered, want)
		}
	}
	// When every member is marked dead, they are still returned (no permanent
	// blackout).
	markPoolURLFailed("pool-4", "http://a")
	markPoolURLFailed("pool-4", "http://c")
	if got := orderPoolCandidates("pool-4", "http://a", usable); len(got) != 3 {
		t.Fatalf("all-dead candidates = %v, want all 3 still tried", got)
	}
}

func TestOrderPoolCandidatesRotatesFromFirst(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	usable := []string{"http://a", "http://b", "http://c"}
	markPoolURLFailed("pool-5", "http://b")
	ordered := orderPoolCandidates("pool-5", "http://b", usable)
	want := []string{"http://c", "http://a", "http://b"}
	for i := range want {
		if ordered[i] != want[i] {
			t.Fatalf("ordered = %v, want %v", ordered, want)
		}
	}
}

// Round-robin over pools must fail over to the next pool when the chosen
// pool's proxy refuses the connection; later requests keep working on the
// healthy member because the dead URL is remembered.
func TestPoolDispatchTransportFailsOverToNextPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	alive := newCountingProxy(t)
	deadURL := "http://127.0.0.1:1"
	source := fakePoolSource{
		"pool-dead":  {ID: "pool-dead", IsActive: true, Type: "http", URLs: []string{deadURL}},
		"pool-alive": {ID: "pool-alive", IsActive: true, Type: "http", URLs: []string{alive.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-dead", "pool-alive"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	for i := 0; i < 3; i++ {
		resp, err := client.Get("http://upstream.test/v1/models")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_ = resp.Body.Close()
	}
	if got := alive.hits.Load(); got != 3 {
		t.Fatalf("alive proxy hits = %d, want 3 (failover from the dead pool)", got)
	}
	if !poolURLRecentlyFailed("pool-dead", deadURL) {
		t.Fatal("dead pool member was not remembered")
	}
}

// A pool whose last probe failed is skipped by rotation: the healthy pool
// serves every request instead of round-robin feeding the dead one.
func TestPoolDispatchTransportSkipsFailedPool(t *testing.T) {
	resetPoolURLFailures()
	t.Cleanup(resetPoolURLFailures)
	alive := newCountingProxy(t)
	failed := newCountingProxy(t)
	source := fakePoolSource{
		"pool-failed": {ID: "pool-failed", IsActive: true, Type: "http", TestStatus: "failed", URLs: []string{failed.server.URL}},
		"pool-ok":     {ID: "pool-ok", IsActive: true, Type: "http", URLs: []string{alive.server.URL}},
	}
	tr := &poolDispatchTransport{
		ids:        []string{"pool-failed", "pool-ok"},
		source:     source,
		counter:    new(atomic.Uint64),
		base:       http.DefaultTransport,
		transports: map[string]http.RoundTripper{},
	}
	client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
	for i := 0; i < 2; i++ {
		resp, err := client.Get("http://upstream.test/v1/models")
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		_ = resp.Body.Close()
	}
	if got := failed.hits.Load(); got != 0 {
		t.Fatalf("failed pool served %d requests, want 0", got)
	}
	if got := alive.hits.Load(); got != 2 {
		t.Fatalf("healthy pool hits = %d, want 2", got)
	}
}

// A single-URL pool binding must use the recording failover client: the old
// per-URL *http.Transport path never marked a dead URL, so provider rotation
// kept picking the dead pool until the half-hourly sweeper noticed.
func TestSingleURLPoolClientRecordsRuntimeFailure(t *testing.T) {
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
	repo := db.NewRepo(database)
	pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "dead", ProxyURL: "http://127.0.0.1:1", Type: "http"})
	if err != nil {
		t.Fatalf("insert pool: %v", err)
	}
	poolID := pool["id"].(string)
	h := &ChatHandler{Client: &http.Client{}, Repo: repo}
	client, err := h.GetClientForConnection(&ConnectionData{ProxyPoolID: poolID})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if client == h.Client {
		t.Fatal("a single-URL pool binding fell back to the direct client")
	}
	if _, err := client.Get("http://upstream.test/probe"); err == nil {
		t.Fatal("expected a transport error through the dead proxy")
	}
	if !poolURLRecentlyFailed(poolID, "http://127.0.0.1:1") {
		t.Fatal("single-URL pool failure was not recorded in the runtime blacklist")
	}
	if !poolHasRecentFailure(poolID) {
		t.Fatal("poolHasRecentFailure = false after the member failed")
	}
}

// A pool typed socks5 (or https) used to fall through getClientForConnection's
// "proxyType == http" branch and hand back the plain client — direct egress
// while the dashboard showed the connection proxied.
func TestGetClientForConnection_Socks5PoolIsNotDirect(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	repo := db.NewRepo(database)
	pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "socks", ProxyURL: "socks5://127.0.0.1:1080", Type: "socks5"})
	if err != nil {
		t.Fatalf("insert pool: %v", err)
	}
	h := &ChatHandler{Client: &http.Client{}, Repo: repo}
	client, err := h.GetClientForConnection(&ConnectionData{ProxyPoolID: pool["id"].(string)})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	if client == h.Client {
		t.Fatal("a socks5-typed pool fell back to the direct client")
	}
	resolver, ok := client.Transport.(interface {
		Proxy(*http.Request) (*url.URL, error)
	})
	if !ok {
		t.Fatalf("pool client transport %T does not resolve a proxy URL", client.Transport)
	}
	req, _ := http.NewRequest(http.MethodGet, "https://api.openai.com/v1/models", nil)
	u, err := resolver.Proxy(req)
	if err != nil || u == nil || u.String() != "socks5://127.0.0.1:1080" {
		t.Fatalf("Proxy = (%v, %v), want socks5://127.0.0.1:1080", u, err)
	}
}

// A request cancelled while the pool transport is choosing a member must keep
// the cancellation as the final error, not be replaced by "no usable url".
func TestPoolFailoverTransportKeepsCancellationError(t *testing.T) {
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
	repo := db.NewRepo(database)
	pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "cancel", ProxyURL: "http://127.0.0.1:1", Type: "http"})
	if err != nil {
		t.Fatalf("insert pool: %v", err)
	}
	tr := &poolFailoverTransport{
		poolID: pool["id"].(string),
		repo:   repo,
		base:   http.DefaultTransport,
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body := &trackingBody{}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://upstream.test/", body)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if _, err := tr.RoundTrip(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if !body.closed {
		t.Fatal("request body was not closed when the request was cancelled before any attempt")
	}
}
