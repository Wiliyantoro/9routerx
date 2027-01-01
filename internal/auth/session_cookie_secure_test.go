// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package auth

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

// L-02: Secure is set when the request arrived over TLS directly or through a
// trusted proxy — never on a bare X-Forwarded-Proto header from an untrusted
// peer (which let any direct HTTP client force the flag and self-DoS login).
func TestSecureCookieRules(t *testing.T) {
	t.Setenv("AUTH_COOKIE_SECURE", "")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("TRUST_PROXY", "false")

	newReq := func(remote, xfp string, withTLS bool) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
		r.RemoteAddr = remote
		if xfp != "" {
			r.Header.Set("X-Forwarded-Proto", xfp)
		}
		if withTLS {
			r.TLS = &tls.ConnectionState{}
		}
		return r
	}

	if !secureCookie(newReq("203.0.113.5:1234", "", true)) {
		t.Error("direct TLS request must get a Secure cookie")
	}
	if !secureCookie(newReq("127.0.0.1:5555", "https", false)) {
		t.Error("loopback reverse proxy with X-Forwarded-Proto https must get a Secure cookie")
	}
	if secureCookie(newReq("203.0.113.5:1234", "https", false)) {
		t.Error("untrusted peer with a forged X-Forwarded-Proto must not get a Secure cookie")
	}
	if secureCookie(newReq("203.0.113.5:1234", "", false)) {
		t.Error("plain HTTP request must not get a Secure cookie")
	}

	// A trusted proxy CIDR makes the header count.
	t.Setenv("TRUSTED_PROXIES", "203.0.113.0/24")
	if !secureCookie(newReq("203.0.113.5:1234", "https", false)) {
		t.Error("peer inside TRUSTED_PROXIES with X-Forwarded-Proto https must get a Secure cookie")
	}
}

// ClearCookie must carry the same Secure attribute as SetCookie for the same
// request, or a browser that scopes Secure cookies separately never drops the
// cookie that was set.
func TestClearCookieMirrorsSecure(t *testing.T) {
	t.Setenv("AUTH_COOKIE_SECURE", "")
	t.Setenv("TRUSTED_PROXIES", "")
	t.Setenv("TRUST_PROXY", "false")

	secureReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	secureReq.RemoteAddr = "127.0.0.1:5555"
	secureReq.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	ClearCookie(rec, secureReq)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName {
		t.Fatalf("ClearCookie cookies = %v", cookies)
	}
	if !cookies[0].Secure {
		t.Error("ClearCookie over a trusted HTTPS proxy must set Secure")
	}

	plainReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	plainReq.RemoteAddr = "127.0.0.1:5555"
	rec2 := httptest.NewRecorder()
	ClearCookie(rec2, plainReq)
	if c := rec2.Result().Cookies(); len(c) != 1 || c[0].Secure {
		t.Errorf("ClearCookie over plain HTTP must not set Secure: %v", c)
	}
}
