// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/auth"
)

// H-04: the login route rejects a Host header that is not a loopback/IP name,
// localhost, the configured listen host or a configured tunnel hostname — the
// DNS-rebinding door that let a public-looking domain reach the fresh-install
// default-password guard from 127.0.0.1.
func TestLoginRejectsUntrustedHost(t *testing.T) {
	authTestEnv(t)
	auth.ResetLoginLimiter()
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)

	post := func(host, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(body))
		if host != "" {
			req.Host = host
		}
		rec := httptest.NewRecorder()
		h.HandleAuthLogin(rec, req)
		return rec
	}

	// The Muse PoC: evil Host + default password must be refused outright.
	rec := post("evil.example:20128", `{"password":"123456","newPassword":"attacker-set"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("login with Host evil.example = %d %s, want 403", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Host not allowed") {
		t.Fatalf("login with Host evil.example body = %s, want the Host rejection", rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.CookieName && c.Value != "" {
			t.Fatal("untrusted Host must not receive a session cookie")
		}
	}

	// The same host on the /v1 alias is the same handler and the same refusal.
	v1 := httptest.NewRequest(http.MethodPost, "/v1/api/auth/login", strings.NewReader(`{"password":"123456"}`))
	v1.Host = "evil.example"
	v1Rec := httptest.NewRecorder()
	h.HandleAuthLogin(v1Rec, v1)
	if v1Rec.Code != http.StatusForbidden {
		t.Fatalf("v1 alias login with Host evil.example = %d, want 403", v1Rec.Code)
	}

	// The TOTP step applies the same gate.
	totp := httptest.NewRequest(http.MethodPost, "/api/auth/login/totp", strings.NewReader(`{"password":"123456","code":"000000"}`))
	totp.Host = "evil.example"
	totpRec := httptest.NewRecorder()
	h.HandleAuthLoginTOTP(totpRec, totp)
	if totpRec.Code != http.StatusForbidden {
		t.Fatalf("TOTP login with Host evil.example = %d, want 403", totpRec.Code)
	}

	// Loopback names and IP literals keep working: the local operator flow.
	for _, host := range []string{"127.0.0.1:20128", "localhost:20128", "[::1]:20128"} {
		rec := post(host, `{"password":"123456"}`)
		if rec.Code == http.StatusForbidden && strings.Contains(rec.Body.String(), "Host not allowed") {
			t.Errorf("login with Host %s was refused as an untrusted host: %s", host, rec.Body.String())
		}
	}
}

// A configured tunnel hostname is part of the allowlist: the login is not
// refused as an untrusted host (the tunnel dashboard-access gate still decides).
func TestLoginAllowsConfiguredTunnelHost(t *testing.T) {
	authTestEnv(t)
	auth.ResetLoginLimiter()
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	storePassword(t, repo, "s3cret-pass")
	if err := repo.UpdateSettingsRaw(map[string]any{
		"tunnelUrl":             "https://my-tunnel.example",
		"tunnelDashboardAccess": true,
	}); err != nil {
		t.Fatalf("seed tunnel: %v", err)
	}
	h := NewDashboardHandler(repo)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"password":"s3cret-pass"}`))
	req.Host = "my-tunnel.example"
	rec := httptest.NewRecorder()
	h.HandleAuthLogin(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login on the configured tunnel host = %d %s, want 200", rec.Code, rec.Body.String())
	}
}

// M-02: with requireLogin=false the backup export stays locked — it needs a
// session, the CLI token or a verified password step-up, not just a dummy
// password header.
func TestExportDatabase_RequireLoginFalseStillNeedsCredential(t *testing.T) {
	authTestEnv(t)
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": false}); err != nil {
		t.Fatalf("disable requireLogin: %v", err)
	}
	h := NewDashboardHandler(repo)

	// Dummy step-up header, no session, no CLI token.
	req := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	req.Header.Set("x-9r-password", "x")
	rec := httptest.NewRecorder()
	h.HandleExportDatabase(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("export with requireLogin=false and a dummy password header = %d, want 401", rec.Code)
	}

	// No header at all is refused the same way.
	req2 := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	rec2 := httptest.NewRecorder()
	h.HandleExportDatabase(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("export with requireLogin=false and no credential = %d, want 401", rec2.Code)
	}
}
