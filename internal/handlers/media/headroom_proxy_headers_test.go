// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package media

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/yanstd888/9routerx/internal/db"
)

// AZ-07: the Headroom proxy forwards the request headers, and the gateway's own
// credential headers (x-9r-access-token / x-9r-cli-token / x-9r-password) were
// forwarded too — to any Headroom URL the settings point at. They must be
// stripped for every target, loopback included.
func TestHeadroomProxyStripsGatewayCredentialHeaders(t *testing.T) {
	var got http.Header
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	database, cleanup := setupEmbeddingsTestDB(t)
	defer cleanup()
	if _, err := database.Exec(`CREATE TABLE settings (id INTEGER PRIMARY KEY, data TEXT NOT NULL)`); err != nil {
		t.Fatalf("create settings: %v", err)
	}
	if _, err := database.Exec(`INSERT INTO settings (id, data) VALUES (1, ?)`, `{"headroomUrl":"`+upstream.URL+`"}`); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	h := &HeadroomHandler{Repo: db.NewRepo(database), Client: upstream.Client()}

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("*", "status")
	req := httptest.NewRequest(http.MethodGet, "/headroom/proxy/status", nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	req.Header.Set("x-9r-access-token", "9rdt_secret_access")
	req.Header.Set("x-9r-cli-token", "cli-secret")
	req.Header.Set("x-9r-password", "dashboard-password")
	req.Header.Set("X-Custom", "kept")
	rec := httptest.NewRecorder()
	h.HandleHeadroomProxy(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	for _, name := range []string{"x-9r-access-token", "x-9r-cli-token", "x-9r-password"} {
		if v := got.Get(name); v != "" {
			t.Errorf("headroom upstream received %s = %q, want it stripped", name, v)
		}
	}
	if got.Get("X-Custom") != "kept" {
		t.Errorf("ordinary header X-Custom = %q, want kept", got.Get("X-Custom"))
	}
}
