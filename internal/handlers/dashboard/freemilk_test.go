// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/middleware"
	"github.com/yanstd888/9routerx/internal/providers/freemilk"
)

func openDashboardRepo(t *testing.T) *db.Repo {
	t.Helper()
	conn, err := db.OpenDatabase(filepath.Join(t.TempDir(), "dashboard.sqlite"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.EnsureCoreSchema(conn); err != nil {
		t.Fatalf("ensure core schema: %v", err)
	}
	return db.NewRepo(conn)
}

func toggleRequest(t *testing.T, h *DashboardHandler, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/settings/freemilk-toggle", strings.NewReader(body))
	rr := httptest.NewRecorder()
	h.HandleToggleFreeMilk(rr, req)
	return rr
}

func TestHandleToggleFreeMilk(t *testing.T) {
	t.Cleanup(func() {
		freemilk.SetEnabledProvider(nil)
		freemilk.SetEnabled(false)
	})
	repo := openDashboardRepo(t)
	h := &DashboardHandler{Repo: repo}

	for _, body := range []string{`not json`, `{}`, `{"enabled":"yes"}`} {
		if rr := toggleRequest(t, h, body); rr.Code != http.StatusBadRequest {
			t.Fatalf("body %q: status %d, want 400", body, rr.Code)
		}
	}

	rr := toggleRequest(t, h, `{"enabled":true}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("enable: status %d, body %s", rr.Code, rr.Body.String())
	}
	var resp struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || !resp.Enabled {
		t.Fatalf("enable response = %+v, err %v", resp, err)
	}
	raw, err := repo.GetSettingsRaw()
	if err != nil || raw["freemilkEnabled"] != true {
		t.Fatalf("stored = %v, err %v; want true", raw["freemilkEnabled"], err)
	}
	if !freemilk.Enabled() {
		t.Fatal("gate must be enabled immediately")
	}

	rr = toggleRequest(t, h, `{"enabled":false}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("disable: status %d, body %s", rr.Code, rr.Body.String())
	}
	raw, err = repo.GetSettingsRaw()
	if err != nil || raw["freemilkEnabled"] != false {
		t.Fatalf("stored = %v, err %v; want false", raw["freemilkEnabled"], err)
	}
	if freemilk.Enabled() {
		t.Fatal("gate must be disabled immediately")
	}
}

func TestHandleToggleFreeMilkRequiresAuth(t *testing.T) {
	t.Cleanup(func() {
		freemilk.SetEnabledProvider(nil)
		freemilk.SetEnabled(false)
	})
	repo := openDashboardRepo(t)
	h := &DashboardHandler{Repo: repo}
	protected := middleware.RequireDashboardAuth(repo)(http.HandlerFunc(h.HandleToggleFreeMilk))

	req := httptest.NewRequest(http.MethodPut, "/api/settings/freemilk-toggle", strings.NewReader(`{"enabled":true}`))
	rr := httptest.NewRecorder()
	protected.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rr.Code)
	}
}
