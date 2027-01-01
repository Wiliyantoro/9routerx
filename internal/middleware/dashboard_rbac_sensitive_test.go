// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/db"
)

// The sensitive surfaces the v1.12.0 audit found open to scoped dashboard
// tokens (H-01/H-02/H-03/M-01/AZ-01..AZ-09). Each row pins the scope decision:
// write/read allowed?, admin always allowed.
func TestAccessTokenScopeMatrixSensitiveRoutes(t *testing.T) {
	cases := []struct {
		method, path string
		write, read  bool
	}{
		// H-01: TOTP enrollment / disable is admin's alone; status stays readable.
		{http.MethodPost, "/api/totp/enroll/start", false, false},
		{http.MethodPost, "/api/totp/enroll/verify", false, false},
		{http.MethodPost, "/api/totp/disable", false, false},
		{http.MethodGet, "/api/totp/status", true, true},
		// H-02: tunnel status and the settings blob carry tunnel/CF/Tailscale secrets.
		{http.MethodGet, "/api/tunnel/status", false, false},
		{http.MethodGet, "/api/settings", false, false},
		// H-03 / AZ-03: history snapshots and rollback.
		{http.MethodGet, "/api/settings/history", false, false},
		{http.MethodPost, "/api/settings/history/12/rollback", false, false},
		// M-01: host control surfaces.
		{http.MethodPost, "/api/tunnel/enable", false, false},
		{http.MethodPost, "/api/tunnel/tailscale-install", false, false},
		{http.MethodPost, "/api/vault/rotate", false, false},
		{http.MethodPost, "/api/cli-tools/connect", false, false},
		{http.MethodPost, "/api/cli-tools/claude-settings", false, false},
		{http.MethodGet, "/api/cli-tools/all-statuses", true, true},
		{http.MethodPost, "/headroom/start", false, false},
		{http.MethodPost, "/headroom/extras", false, false},
		{http.MethodGet, "/headroom/status", true, true},
		{http.MethodGet, "/headroom/proxy/dashboard", false, false},
		{http.MethodPost, "/api/proxy-pools/vercel-deploy", false, false},
		{http.MethodPost, "/api/jailbreak/import", false, false},
		// M-05: dashboard-triggered outbound fetch/proxy surfaces.
		{http.MethodPost, "/api/settings/proxy-test", false, false},
		{http.MethodGet, "/api/providers/suggested-models", false, false},
		// AZ-01: every OAuth auto-import / import.
		{http.MethodGet, "/api/oauth/commandcode/auto-import", false, false},
		{http.MethodPost, "/api/oauth/codex/bulk-import", false, false},
		// AZ-09: raw header overrides.
		{http.MethodGet, "/api/providers/openai/overrides", false, false},
		// AZ-05: content-bearing reads and log deletion.
		{http.MethodGet, "/api/usage/request-details/abc", false, false},
		{http.MethodGet, "/api/security-log", false, false},
		{http.MethodGet, "/api/security-logs", false, false},
		{http.MethodDelete, "/api/security-log", false, false},
		{http.MethodGet, "/api/translator/console-logs", false, false},
		{http.MethodDelete, "/api/translator/console-logs", false, false},
		{http.MethodGet, "/api/audit", false, false},
		{http.MethodGet, "/api/sessions/memories", false, false},
		{http.MethodGet, "/api/usage/export", false, false},
		// AZ-06: side-effect GETs behave like writes for scope.
		{http.MethodGet, "/api/oauth/autoclaw/authorize", true, false},
		{http.MethodGet, "/api/oauth/codex/poll-status", true, false},
		{http.MethodGet, "/api/notifications/scan", true, false},
		{http.MethodGet, "/api/usage/conn-1", true, false},
		{http.MethodGet, "/api/providers/openai/models", true, false},
		{http.MethodGet, "/api/media-providers/tts/openai/voices", true, false},
		{http.MethodGet, "/api/doctor", true, false},
		{http.MethodGet, "/api/update/check", true, false},
		// Unchanged benign reads stay readable.
		{http.MethodGet, "/api/combos", true, true},
		{http.MethodGet, "/api/usage/dashboard", true, true},
		{http.MethodGet, "/api/burn-rate", true, true},
	}
	for _, tc := range cases {
		if got := AccessTokenScopeAllows("write", tc.method, tc.path); got != tc.write {
			t.Errorf("write %s %s = %v, want %v", tc.method, tc.path, got, tc.write)
		}
		if got := AccessTokenScopeAllows("read", tc.method, tc.path); got != tc.read {
			t.Errorf("read %s %s = %v, want %v", tc.method, tc.path, got, tc.read)
		}
		if !AccessTokenScopeAllows("admin", tc.method, tc.path) {
			t.Errorf("admin %s %s must stay allowed", tc.method, tc.path)
		}
	}
}

// Gate-level proof: scoped tokens answer 403 on the sensitive surfaces, the
// admin scope answers 200 (the handler behind the gate is a stub 200).
func TestSensitiveRoutesRequireAdminScope(t *testing.T) {
	t.Setenv("JWT_SECRET", "middleware-test-secret")
	t.Setenv("DATA_DIR", t.TempDir())
	database, cleanup := setupTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)

	plainWrite := "9rdt_rbacgap_write00"
	plainRead := "9rdt_rbacgap_read000"
	plainAdmin := "9rdt_rbacgap_admin00"
	mintToken(t, repo, plainWrite, "write")
	mintToken(t, repo, plainRead, "read")
	mintToken(t, repo, plainAdmin, "admin")

	gate := RequireDashboardAuth(repo)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	run := func(token, method, path string) int {
		InvalidateDashboardTokenCache()
		req := httptest.NewRequest(method, path, nil)
		req.Header.Set(DashboardAccessTokenHeader, token)
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, req)
		return rec.Code
	}

	rows := []struct{ method, path string }{
		{http.MethodPost, "/api/totp/enroll/start"},
		{http.MethodPost, "/api/totp/disable"},
		{http.MethodGet, "/api/tunnel/status"},
		{http.MethodGet, "/api/settings/history"},
		{http.MethodPost, "/api/settings/history/7/rollback"},
		{http.MethodPost, "/api/vault/rotate"},
		{http.MethodGet, "/api/oauth/commandcode/auto-import"},
		{http.MethodGet, "/api/providers/openai/overrides"},
	}
	for _, row := range rows {
		if code := run(plainWrite, row.method, row.path); code != http.StatusForbidden {
			t.Errorf("write token %s %s = %d, want 403", row.method, row.path, code)
		}
		if code := run(plainRead, row.method, row.path); code != http.StatusForbidden {
			t.Errorf("read token %s %s = %d, want 403", row.method, row.path, code)
		}
		if code := run(plainAdmin, row.method, row.path); code != http.StatusOK {
			t.Errorf("admin token %s %s = %d, want 200", row.method, row.path, code)
		}
	}

	// An admin dashboard session keeps working on the same surfaces.
	sessionToken, err := auth.Sign(auth.Secret(), time.Now())
	if err != nil {
		t.Fatalf("sign session: %v", err)
	}
	for _, row := range rows {
		req := httptest.NewRequest(row.method, row.path, nil)
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: sessionToken})
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("admin session %s %s = %d, want 200", row.method, row.path, rec.Code)
		}
	}
}

// AZ-06: the side-effect GETs are CSRF-checked for cookie sessions exactly like
// a write, while a same-origin / headerless caller keeps working.
func TestRequireDashboardAuthChecksOriginOnSideEffectGETs(t *testing.T) {
	t.Setenv("JWT_SECRET", "middleware-test-secret")
	t.Setenv("DATA_DIR", t.TempDir())
	database, cleanup := setupTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)

	gate := RequireDashboardAuth(repo)(okHandler())
	token, err := auth.Sign(auth.Secret(), time.Now())
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	serve := func(path string, headers map[string]string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: token})
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		gate.ServeHTTP(rec, req)
		return rec.Code
	}

	paths := []string{
		"/api/oauth/autoclaw/authorize",
		"/api/oauth/codex/poll-status",
		"/api/notifications/scan",
		"/api/usage/conn-1",
		"/api/providers/openai/models",
	}
	for _, path := range paths {
		if code := serve(path, map[string]string{"Origin": "https://evil.example"}); code != http.StatusForbidden {
			t.Errorf("cross-site GET %s = %d, want 403", path, code)
		}
		if code := serve(path, map[string]string{"Origin": "http://example.com"}); code != http.StatusOK {
			t.Errorf("same-origin GET %s = %d, want 200", path, code)
		}
		// No Origin header (curl / CLI) still passes the CSRF gate.
		if code := serve(path, nil); code != http.StatusOK {
			t.Errorf("headerless GET %s = %d, want 200", path, code)
		}
	}
}
