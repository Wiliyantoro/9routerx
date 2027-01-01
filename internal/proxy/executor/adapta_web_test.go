package executor

import (
	"context"
	"encoding/base64"
	json "encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy"
)

func adaptaTestJWT(t *testing.T, client string) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, time.Now().Add(time.Hour).Unix())))
	return header + "." + payload + "." + client
}

func TestAdaptaClientJWTAndMessages(t *testing.T) {
	if got := adaptaClientJWT("__client=eyJabc"); got != "eyJabc" {
		t.Fatalf("client jwt = %q", got)
	}
	messages, err := adaptaMessages([]byte(`{"messages":[{"role":"system","content":"be brief"},{"role":"user","content":"hi"}]}`))
	if err != nil || len(messages) != 1 {
		t.Fatalf("messages = %+v err=%v", messages, err)
	}
	first := messages[0].(map[string]any)
	parts := first["parts"].([]any)
	text := parts[0].(map[string]any)["text"].(string)
	if !strings.HasPrefix(text, "be brief\n\nhi") {
		t.Fatalf("injected text = %q", text)
	}
}

func TestForwardAdaptaWeb(t *testing.T) {
	SetWebExecutorsEnabled(true)
	t.Cleanup(func() { SetWebExecutorsEnabled(false) })

	clientJWT := fmt.Sprintf("adapta-client-%d", time.Now().UnixNano())
	clerk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != "__client="+clientJWT {
			t.Errorf("cookie = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/client":
			_, _ = w.Write([]byte(`{"response":{"sessions":[{"id":"sess-1","status":"active"}]}}`))
		case "/v1/client/sessions/sess-1/tokens":
			_, _ = w.Write([]byte(`{"jwt":"` + adaptaTestJWT(t, clientJWT) + `"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer clerk.Close()

	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat/stream/v1" || !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer eyJ") {
			t.Errorf("path=%q auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		var payload map[string]any
		body := make([]byte, 1<<15)
		n, _ := r.Body.Read(body)
		if json.Unmarshal(body[:n], &payload) != nil || payload["aiModelId"] != float64(14) {
			t.Errorf("payload = %+v", payload)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"text-delta\",\"id\":\"quick-response\",\"delta\":\"hidden\"}\n" +
			"data: {\"type\":\"text-delta\",\"id\":\"msg\",\"delta\":\"adapta\"}\n" +
			"data: {\"type\":\"text-delta\",\"id\":\"msg\",\"delta\":\"-ok\"}\n" +
			"data: {\"type\":\"done\"}\n"))
	}))
	defer app.Close()

	req := &Request{
		Ctx:      proxy.WithAllowLoopback(context.Background()),
		Client:   app.Client(),
		APIKey:   "__client=" + clientJWT,
		Body:     []byte(`{"model":"adapta-web/adapta-one","messages":[{"role":"user","content":"hi"}]}`),
		ConnData: map[string]any{"clerkUrl": clerk.URL},
		Config:   &providers.ProviderConfig{BaseURL: app.URL, AuthHeader: "Authorization", AuthScheme: "bearer"},
	}
	rec := httptest.NewRecorder()
	if err := ForwardAdaptaWeb(rec, req); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(rec.Body.String(), "adapta-ok") || strings.Contains(rec.Body.String(), "hidden") {
		t.Fatalf("body = %s", rec.Body.String())
	}
}

// Two client tokens that share a 32-byte prefix must not share a cached
// session: the cache key is the whole token.
func TestAdaptaSessionJWTCacheKeysWholeToken(t *testing.T) {
	prefix := strings.Repeat("p", 32)
	clerk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie := r.Header.Get("Cookie")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/v1/client":
			_, _ = w.Write([]byte(`{"response":{"sessions":[{"id":"sess-` + cookie + `","status":"active"}]}}`))
		case strings.HasPrefix(r.URL.Path, "/v1/client/sessions/"):
			_, _ = w.Write([]byte(`{"jwt":"` + adaptaTestJWT(t, r.URL.Path) + `"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer clerk.Close()

	sessionJWT := func(suffix string) string {
		req := &Request{
			Ctx:      proxy.WithAllowLoopback(context.Background()),
			Client:   clerk.Client(),
			APIKey:   "__client=" + prefix + suffix,
			ConnData: map[string]any{"clerkUrl": clerk.URL},
		}
		token, err := adaptaSessionJWT(req.Ctx, req)
		if err != nil {
			t.Fatalf("adaptaSessionJWT(%q): %v", suffix, err)
		}
		return token
	}
	if a, b := sessionJWT("A"), sessionJWT("B"); a == b {
		t.Fatalf("both tokens resolved to the same session JWT %q", a)
	}
}

// With web executors disabled the lane must refuse before it touches the
// stored Clerk credential or the upstream, like every other web-session lane.
func TestForwardAdaptaWebHonorsWebExecutorGate(t *testing.T) {
	SetWebExecutorsEnabled(false)
	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	t.Cleanup(func() { SetWebExecutorsEnabled(false) })

	var hits int
	clerk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer clerk.Close()
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer app.Close()

	req := &Request{
		Ctx:      proxy.WithAllowLoopback(context.Background()),
		Client:   app.Client(),
		APIKey:   "__client=" + adaptaTestJWT(t, "client"),
		Body:     []byte(`{"model":"adapta-web/adapta-one","messages":[{"role":"user","content":"hi"}]}`),
		ConnData: map[string]any{"clerkUrl": clerk.URL},
		Config:   &providers.ProviderConfig{BaseURL: app.URL},
	}
	rec := httptest.NewRecorder()
	if err := ForwardAdaptaWeb(rec, req); err == nil {
		t.Fatal("adapta-web ran while web executors were disabled")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if hits != 0 {
		t.Fatalf("upstream touched %d times while disabled", hits)
	}
}

// The cache is bounded and drops expired entries, so distinct client tokens
// cannot grow it forever.
func TestAdaptaSessionJWTCacheIsBounded(t *testing.T) {
	adaptaJWTMu.Lock()
	saved := adaptaJWTs
	adaptaJWTs = map[string]adaptaJWT{}
	defer func() {
		adaptaJWTs = saved
		adaptaJWTMu.Unlock()
	}()
	now := time.Now()
	const overflow = 25
	adaptaJWTs["expired"] = adaptaJWT{token: "old", expiry: now.Add(-time.Minute)}
	for i := 0; i < adaptaJWTCacheMax+overflow; i++ {
		adaptaJWTCacheStore(
			"key-"+strconv.Itoa(i),
			adaptaJWT{token: "tok", expiry: now.Add(time.Duration(i+1) * time.Minute)},
			now,
		)
	}
	if _, ok := adaptaJWTs["expired"]; ok {
		t.Fatal("expired cache entry survived insertion")
	}
	if len(adaptaJWTs) != adaptaJWTCacheMax {
		t.Fatalf("cache size = %d, want %d", len(adaptaJWTs), adaptaJWTCacheMax)
	}
	if _, ok := adaptaJWTs["key-0"]; ok {
		t.Fatal("soonest-expiring entry was not evicted")
	}
	if _, ok := adaptaJWTs["key-"+strconv.Itoa(overflow)]; !ok {
		t.Fatal("oldest retained entry missing from cache")
	}
	if _, ok := adaptaJWTs["key-"+strconv.Itoa(adaptaJWTCacheMax+overflow-1)]; !ok {
		t.Fatal("newest entry missing from cache")
	}
	// Replacing an existing key in a full cache must not evict another entry.
	oldestKept := "key-" + strconv.Itoa(overflow)
	nextKept := "key-" + strconv.Itoa(overflow+1)
	adaptaJWTCacheStore(oldestKept, adaptaJWT{token: "updated", expiry: now.Add(time.Hour)}, now)
	if adaptaJWTs[oldestKept].token != "updated" {
		t.Fatal("existing entry was not replaced")
	}
	if _, ok := adaptaJWTs[nextKept]; !ok || len(adaptaJWTs) != adaptaJWTCacheMax {
		t.Fatalf("replacing an entry changed the cache size: %d", len(adaptaJWTs))
	}
}

// Expired-entry cleanup must work on its own, without capacity eviction masking it.
func TestAdaptaSessionJWTCacheEvictsExpiredBelowCapacity(t *testing.T) {
	adaptaJWTMu.Lock()
	saved := adaptaJWTs
	adaptaJWTs = map[string]adaptaJWT{}
	defer func() {
		adaptaJWTs = saved
		adaptaJWTMu.Unlock()
	}()
	now := time.Now()
	adaptaJWTs["expired"] = adaptaJWT{token: "old", expiry: now.Add(-time.Minute)}
	adaptaJWTCacheStore("live", adaptaJWT{token: "tok", expiry: now.Add(time.Hour)}, now)
	if _, ok := adaptaJWTs["expired"]; ok {
		t.Fatal("expired entry survived while the cache was below capacity")
	}
	if len(adaptaJWTs) != 1 {
		t.Fatalf("cache size = %d, want 1", len(adaptaJWTs))
	}
}
