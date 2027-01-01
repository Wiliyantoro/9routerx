package dashboard

import (
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type gheCatalogTransport func(*http.Request) (*http.Response, error)

func (f gheCatalogTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGHEModelCatalogUsesNativeAPIAndPersistsFormats(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	data, _ := json.Marshal(map[string]any{"accessToken": "oauth-fixture", "apiKey": "independent", "alias": "mine", "providerSpecificData": map[string]any{"gheUrl": "https://enterprise.example", "copilotToken": "cached-derived", "copilotTokenExpiresAt": time.Now().Add(time.Hour).Unix(), "copilotApiUrl": "https://api.enterprise.example/responses", "copilotProxyUrl": "https://nes.enterprise.example"}})
	if _, err := repo.RawDB().Exec(`INSERT INTO providerConnections (id,provider,authType,isActive,data,createdAt,updatedAt) VALUES('ghe-catalog','ghe-copilot','oauth',1,?,'2026-01-01','2026-01-01')`, string(data)); err != nil {
		t.Fatal(err)
	}
	calls := 0
	client := &http.Client{Transport: gheCatalogTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != "https://api.enterprise.example/models" || r.Header.Get("Authorization") != "Bearer cached-derived" {
			t.Fatalf("wrong catalog request %s %v", r.URL, r.Header)
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"claude-discovered","capabilities":{"type":"chat"},"supported_endpoints":["/v1/messages","/chat/completions"],"policy":{"state":"enabled"}},{"id":"gpt-discovered","capabilities":{"type":"chat"},"supported_endpoints":[{"endpoint":"/responses"}]},{"id":"nes","capabilities":{"type":"completion"},"policy":{"state":"enabled"}},{"id":"blocked","capabilities":{"type":"chat"},"policy":{"state":"disabled"}}]}`))}, nil
	})}
	h := NewDashboardHandler(repo)
	router := chi.NewRouter()
	router.Get("/api/providers/{id}/models", h.HandleGetConnectionModels)
	req := httptest.NewRequest(http.MethodGet, "/api/providers/ghe-catalog/models", nil)
	req = req.WithContext(withProbeClient(req.Context(), client))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != 200 || calls != 1 {
		t.Fatalf("catalog=%d calls=%d %s", rec.Code, calls, rec.Body)
	}
	var out struct {
		Models []CopilotModel `json:"models"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if len(out.Models) != 2 {
		t.Fatalf("models=%v", out.Models)
	}
	conn, _ := repo.GetProviderConnectionByID("ghe-catalog")
	var saved map[string]any
	_ = json.Unmarshal([]byte(conn.Data), &saved)
	psd, _ := saved["providerSpecificData"].(map[string]any)
	formats, _ := psd["gheModelFormats"].(map[string]any)
	if formats["claude-discovered"] != "claude" || formats["gpt-discovered"] != "openai-responses" || saved["apiKey"] != "independent" || psd["copilotToken"] != "cached-derived" {
		t.Fatalf("saved=%v", saved)
	}
	if strings.Contains(rec.Body.String(), "oauth-fixture") || strings.Contains(rec.Body.String(), "cached-derived") {
		t.Fatal("catalog leaked credentials")
	}
}

func TestGHECatalogRejectInvalidJSON(t *testing.T) {
	if _, _, err := parseGHECatalog([]byte("not JSON")); err == nil {
		t.Fatal("accepted invalid catalog")
	}
}

// A bound proxy pool with no usable URL must abort the catalogue fetch. The
// old code discarded probeHTTPClient's error, so ghecopilot.Client(nil)
// substituted a direct-egress client and the stored Copilot credential could
// leave from the host's own IP.
func TestGHEModelCatalogRefusesBoundPoolWithoutUsableURL(t *testing.T) {
	repo, cleanup := setupProbeTestDB(t)
	defer cleanup()

	hits := 0
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer upstream.Close()

	const poolID = "ghe-pool-all-disabled"
	if _, err := repo.RawDB().Exec(
		`INSERT INTO proxyPools (id, isActive, data, createdAt, updatedAt) VALUES (?, 1, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		poolID, `{"urls":["http://dead:8080"],"health":{"http://dead:8080":{"disabled":true}}}`,
	); err != nil {
		t.Fatalf("insert pool: %v", err)
	}
	data, _ := json.Marshal(map[string]any{
		"accessToken": "oauth-fixture",
		"apiKey":      "independent",
		"providerSpecificData": map[string]any{
			"gheUrl":                "https://enterprise.example",
			"copilotToken":          "cached-derived",
			"copilotTokenExpiresAt": time.Now().Add(time.Hour).Unix(),
			"copilotApiUrl":         upstream.URL,
			"proxyPoolId":           poolID,
		},
	})
	if _, err := repo.RawDB().Exec(`INSERT INTO providerConnections (id,provider,authType,isActive,data,createdAt,updatedAt) VALUES('ghe-pool','ghe-copilot','oauth',1,?,'2026-01-01','2026-01-01')`, string(data)); err != nil {
		t.Fatal(err)
	}

	h := NewDashboardHandler(repo)
	router := chi.NewRouter()
	router.Get("/api/providers/{id}/models", h.HandleGetConnectionModels)
	req := httptest.NewRequest(http.MethodGet, "/api/providers/ghe-pool/models", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status=%d body=%s, want 502", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "no usable url") {
		t.Fatalf("body=%s, want the proxy-pool refusal", rec.Body)
	}
	if hits != 0 {
		t.Fatalf("catalogue fetch reached the upstream %d times, want no egress", hits)
	}
}
