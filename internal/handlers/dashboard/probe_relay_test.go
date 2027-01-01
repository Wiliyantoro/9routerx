// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/proxy"
)

// "Test Connection" on a relayed connection must exercise the relay. It used to
// skip the pool entirely, so the probe answered from the host's own IP: it could
// pass while production traffic failed, fail while the relay was healthy, and
// it published the egress IP on the very request run to confirm a proxy.

func TestProbeRelayClient_RoutesThroughTheRelay(t *testing.T) {
	var gotTarget, gotPath, gotHost string
	var hitRelay bool

	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitRelay = true
		gotTarget = r.Header.Get("x-relay-target")
		gotPath = r.Header.Get("x-relay-path")
		gotHost = r.Host
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o"}]}`))
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "https://api.openai.com/v1/models", "")
	if client == nil {
		t.Fatal("a relay pool must produce a probe client, got nil")
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe through relay: %v", err)
	}
	defer resp.Body.Close()

	if !hitRelay {
		t.Fatal("the probe never reached the relay host")
	}
	if gotTarget != "https://api.openai.com" {
		t.Errorf("x-relay-target = %q, want the provider origin", gotTarget)
	}
	if gotPath != "/v1/models" {
		t.Errorf("x-relay-path = %q, want the provider path", gotPath)
	}
	if gotHost == "api.openai.com" {
		t.Error("the request must be addressed to the relay host, not the provider")
	}
}

// A configured base URL is often the API root (https://host/v1) while the
// probe requests a child path (/v1/models). The relay destination must follow
// the actual request URL, as production relay headers do, or the probe asks
// the relay for the bare base path and misreads the response.
func TestProbeRelayClient_UsesRequestTargetWhenUpstreamIsBase(t *testing.T) {
	var gotTarget, gotPath string
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTarget = r.Header.Get("x-relay-target")
		gotPath = r.Header.Get("x-relay-path")
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "https://inference-api.nousresearch.com/v1", "")
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://inference-api.nousresearch.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe through relay: %v", err)
	}
	defer resp.Body.Close()

	if gotTarget != "https://inference-api.nousresearch.com" {
		t.Errorf("x-relay-target = %q, want the request origin", gotTarget)
	}
	if gotPath != "/v1/models" {
		t.Errorf("x-relay-path = %q, want the request path", gotPath)
	}
}

// The relay's own scheme must be honoured, not forced to https: a self-hosted
// relay on http would otherwise get a TLS handshake it cannot answer.
func TestProbeRelayClient_KeepsRelayScheme(t *testing.T) {
	var sawPlaintext bool
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sawPlaintext = true
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "http://provider.internal/v1/models", "")
	if client == nil {
		t.Fatal("expected a probe client for an http relay")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://provider.internal/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe through an http relay: %v", err)
	}
	defer resp.Body.Close()
	if !sawPlaintext {
		t.Error("the probe did not reach the relay over its own scheme")
	}
}

func TestSplitRelayTarget(t *testing.T) {
	tests := []struct {
		raw        string
		wantOrigin string
		wantPath   string
		wantOK     bool
	}{
		{"https://api.openai.com/v1/models", "https://api.openai.com", "/v1/models", true},
		{"https://api.openai.com", "https://api.openai.com", "/", true},
		{"https://api.openai.com/v1/models?limit=5", "https://api.openai.com", "/v1/models?limit=5", true},
		{"https://opencode.ai/zen/v1/usage", "https://opencode.ai", "/zen/v1/usage", true},
		{"not a url", "", "", false},
		{"", "", "", false},
	}
	for _, tt := range tests {
		got, ok := splitRelayTarget(tt.raw)
		if ok != tt.wantOK {
			t.Errorf("splitRelayTarget(%q) ok = %v, want %v", tt.raw, ok, tt.wantOK)
			continue
		}
		if !ok {
			continue
		}
		if got.origin != tt.wantOrigin || got.path != tt.wantPath {
			t.Errorf("splitRelayTarget(%q) = %s + %s, want %s + %s",
				tt.raw, got.origin, got.path, tt.wantOrigin, tt.wantPath)
		}
	}
}

func TestNewProbeRelayClient_RejectsUnusableInput(t *testing.T) {
	for _, tt := range []struct {
		name     string
		relay    string
		upstream string
	}{
		{"no relay host", "", "https://api.openai.com/v1/models"},
		{"unparseable relay", "not a url", "https://api.openai.com/v1/models"},
		{"relay without scheme", "relay.example", "https://api.openai.com/v1/models"},
		{"unparseable upstream", "https://relay.example", "garbage"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newProbeRelayClient(tt.relay, tt.upstream, "")
			if client == nil {
				t.Fatal("unusable relay input must produce a failing client, not nil")
			}
			if !proxy.ForbidsDirectReplay(client) {
				t.Error("the failing relay client must forbid the direct replay")
			}
			req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
			if err != nil {
				t.Fatalf("build request: %v", err)
			}
			if _, err := client.Do(req); err == nil {
				t.Error("the failing relay client must not dial anything")
			}
		})
	}
}

// A registry-default provider has no baseUrl on the connection. The probe
// request itself is then the destination the relay must forward to; an empty
// upstream must not turn into a nil client (and a direct dial).
func TestProbeRelayClient_DerivesTargetFromRequestWhenUpstreamUnknown(t *testing.T) {
	var gotTarget, gotPath string
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTarget = r.Header.Get("x-relay-target")
		gotPath = r.Header.Get("x-relay-path")
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "", "")
	if client == nil {
		t.Fatal("a relay pool must produce a probe client, got nil")
	}
	if !proxy.ForbidsDirectReplay(client) {
		t.Error("a relay probe client must forbid the direct replay")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models?limit=5", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe through relay: %v", err)
	}
	defer resp.Body.Close()

	if gotTarget != "https://api.openai.com" {
		t.Errorf("x-relay-target = %q, want the request origin", gotTarget)
	}
	if gotPath != "/v1/models?limit=5" {
		t.Errorf("x-relay-path = %q, want the request path", gotPath)
	}
}

// A relay secret gates the relay function, so it must never cross a plaintext
// link: production RelayTransportWithSecret refuses it, and the probe must too.
func TestProbeRelayClient_RefusesSecretOverPlainHTTP(t *testing.T) {
	var hits int32
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "https://api.openai.com/v1/models", "s3cret")
	if client == nil {
		t.Fatal("a refused relay must still produce a failing client, not nil")
	}
	if !proxy.ForbidsDirectReplay(client) {
		t.Error("the refused relay client must forbid the direct replay")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if _, err := client.Do(req); err == nil {
		t.Error("a secret over http must fail, not dial")
	}
	if atomic.LoadInt32(&hits) != 0 {
		t.Error("the relay was dialed with a secret over plaintext")
	}
}

// A relay deployed at a non-root path (Netlify's /.netlify/functions/relay)
// must be asked at that path. Rewriting the dial URL to "/" missed the function
// and could even read a default page as a 2xx.
func TestProbeRelayClient_KeepsRelayPathWhenUpstreamUnknown(t *testing.T) {
	var gotRequestPath, gotQuery, gotTarget, gotPath string
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRequestPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotTarget = r.Header.Get("x-relay-target")
		gotPath = r.Header.Get("x-relay-path")
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL+"/.netlify/functions/relay?token=abc", "", "")
	if client == nil {
		t.Fatal("a relay pool must produce a probe client, got nil")
	}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("probe through relay: %v", err)
	}
	defer resp.Body.Close()

	if gotRequestPath != "/.netlify/functions/relay" {
		t.Errorf("request path = %q, want the relay's own path", gotRequestPath)
	}
	if gotQuery != "token=abc" {
		t.Errorf("request query = %q, want the relay's own query", gotQuery)
	}
	if gotTarget != "https://api.openai.com" || gotPath != "/v1/models" {
		t.Errorf("relay headers = %q + %q, want the provider origin and path", gotTarget, gotPath)
	}
}

// A relay 30x to another origin must not be followed: the probe carries a
// credential to the endpoint the operator configured, and the relay is that
// endpoint. Without the redirect policy the client chased the hop and the
// relay saw the request again.
func TestProbeRelayClient_RefusesCrossOriginRedirect(t *testing.T) {
	var hits int32
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		http.Redirect(w, r, "http://elsewhere.invalid/next", http.StatusFound)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "", "")
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if _, err := client.Do(req); err == nil {
		t.Fatal("relay probe followed a cross-origin redirect")
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("relay received %d requests, want 1", got)
	}
}

// A same-origin hop stays allowed: relays commonly redirect a path.
func TestProbeRelayClient_FollowsSameOriginRedirect(t *testing.T) {
	var hits int32
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&hits, 1) == 1 {
			http.Redirect(w, r, "/next", http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer relay.Close()

	client := newProbeRelayClient(relay.URL, "", "")
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://api.openai.com/v1/models", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("same-origin redirect: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Errorf("relay received %d requests, want 2", got)
	}
}

// The test endpoint on a connection bound to an edge-relay pool with no baseUrl
// must probe through the relay. Before the fix the relay client came back nil,
// connectionProbeDo substituted defaultProbeClient, and the stored credential
// left from the host's own IP.
func TestTestConnectionRelayProbeWithoutBaseURLStaysOnRelay(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()

	var relayHits int32
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&relayHits, 1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o"}]}`))
	}))
	defer relay.Close()

	const poolID = "pool-edge-relay-empty-base"
	if _, err := repo.RawDB().Exec(
		`INSERT INTO proxyPools (id, isActive, data, createdAt, updatedAt) VALUES (?, 1, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		poolID, fmt.Sprintf(`{"urls":[%q],"type":"vercel"}`, relay.URL),
	); err != nil {
		t.Fatalf("insert pool: %v", err)
	}

	const connID = "conn-edge-relay-empty-base"
	if err := repo.CreateProviderConnectionFull(connID, "openai", "apikey", "OpenAI", nil,
		fmt.Sprintf(`{"apiKey":"sk-test","providerSpecificData":{"proxyPoolId":%q}}`, poolID)); err != nil {
		t.Fatalf("create connection: %v", err)
	}

	origDefault, origDirect := defaultProbeClient, directProbeClient
	defer func() { defaultProbeClient, directProbeClient = origDefault, origDirect }()
	var defaultCalls, directCalls int32
	defaultProbeClient = &http.Client{Transport: probeStubTransport{calls: &defaultCalls}}
	directProbeClient = &http.Client{Transport: probeStubTransport{calls: &directCalls}}

	status, _ := postTestConnection(t, repo, connID)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if got := atomic.LoadInt32(&relayHits); got == 0 {
		t.Error("the probe never reached the bound relay")
	}
	if got := atomic.LoadInt32(&defaultCalls); got != 0 {
		t.Errorf("defaultProbeClient called %d times, want the relay path", got)
	}
	if got := atomic.LoadInt32(&directCalls); got != 0 {
		t.Errorf("directProbeClient called %d times, want no direct egress", got)
	}
}

// The pool-type test endpoint and the connection probe must agree on what a
// relay is. Both now read ProxyPool.IsEdgeRelay, so a fifth edge platform is
// added in one place rather than to every caller's own list — and the two paths
// cannot drift apart again. netlify joined in issue #250.
func TestEdgeRelayPoolTypesAreClassifiedOnce(t *testing.T) {
	for _, poolType := range []string{"vercel", "cloudflare", "deno", "netlify"} {
		pool := &db.ProxyPool{Type: poolType}
		if !pool.IsEdgeRelay() {
			t.Errorf("pool type %q is an edge relay and must not be dialed as an HTTP proxy", poolType)
		}
	}
	for _, poolType := range []string{"http", "", "socks5"} {
		pool := &db.ProxyPool{Type: poolType}
		if pool.IsEdgeRelay() {
			t.Errorf("pool type %q is a dialable proxy, not a relay", poolType)
		}
	}
	var missing *db.ProxyPool
	if missing.IsEdgeRelay() {
		t.Error("a missing pool is not a relay")
	}
}
