// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/middleware"
)

// M-01 / AZ-02: a write-scope dashboard token writes only allowlisted operator
// settings. The password-change path (newPassword/currentPassword) and the
// host-control keys are admin-only, and a key nobody allowlisted fails closed.
func TestUpdateSettings_ScopedTokenAllowlistAndPasswordPath(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)

	const writeToken = "9rdt_write_allowlist"
	const adminToken = "9rdt_admin_allowlist"
	mintDashboardAccessToken(t, repo, writeToken, db.DashboardTokenScopeWrite)
	mintDashboardAccessToken(t, repo, adminToken, db.DashboardTokenScopeAdmin)

	put := func(token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(middleware.DashboardAccessTokenHeader, token)
		rec := httptest.NewRecorder()
		h.HandleUpdateSettings(rec, req)
		return rec
	}

	for _, body := range []string{
		`{"newPassword":"attacker-set","currentPassword":""}`,
		`{"sessionRevokedBefore":0}`,
		`{"allowPrivateProviderURLs":true}`,
		`{"tunnelToken":"attacker"}`,
		`{"someFutureSetting":true}`,
	} {
		if rec := put(writeToken, body); rec.Code != http.StatusForbidden {
			t.Errorf("write token on %s = %d, want 403", body, rec.Code)
		}
	}
	// The refused password change must not have rotated the stored hash.
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if _, ok := raw["password"]; ok {
		if hash, _ := raw["password"].(string); hash != "" && h.verifyDashboardPassword("attacker-set") {
			t.Error("write token changed the dashboard password")
		}
	}

	// An allowlisted operator setting is still writable by the write scope.
	if rec := put(writeToken, `{"fallbackStrategy":"round-robin"}`); rec.Code != http.StatusOK {
		t.Fatalf("write token on allowlisted setting = %d %s, want 200", rec.Code, rec.Body.String())
	}

	// The admin scope keeps the auth surfaces (the session's equal).
	if rec := put(adminToken, `{"allowPrivateProviderURLs":true}`); rec.Code != http.StatusOK {
		t.Fatalf("admin token on allowPrivateProviderURLs = %d %s, want 200", rec.Code, rec.Body.String())
	}
}
