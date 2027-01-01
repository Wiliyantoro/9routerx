// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package auth

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSignVerifyRoundTrip(t *testing.T) {
	token, err := Sign("test-secret", time.Now())
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if !Verify(token, "test-secret") {
		t.Error("valid token should verify")
	}
	if Verify(token, "wrong-secret") {
		t.Error("token must not verify with a different secret")
	}
}

func TestVerifyRejectsBadInput(t *testing.T) {
	secret := "test-secret"
	token, _ := Sign(secret, time.Now())

	cases := map[string]struct {
		token  string
		secret string
	}{
		"empty token":     {"", secret},
		"empty secret":    {token, ""},
		"not a jwt":       {"not-a-jwt", secret},
		"tampered":        {token + "x", secret},
		"truncated":       {token[:len(token)-4], secret},
		"wrong signature": {"aaa.bbb.ccc", secret},
	}
	for name, c := range cases {
		if Verify(c.token, c.secret) {
			t.Errorf("%s: expected verification to fail", name)
		}
	}
}

func TestVerifyRejectsExpired(t *testing.T) {
	secret := "test-secret"
	expired, err := Sign(secret, time.Now().Add(-25*time.Hour))
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if Verify(expired, secret) {
		t.Error("a token older than the 24h TTL must fail")
	}
}

func TestDecodeClaimsRejectsMissingExp(t *testing.T) {
	const secret = "test-secret"
	// exp=0 is what a token minted without an expiry looks like. Verify already
	// refuses it; decodeClaims (SessionClaimSet) must not hand out its claims.
	token, err := signClaims(secret, SessionClaims{Authenticated: true, Iat: time.Now().Unix()})
	if err != nil {
		t.Fatalf("signClaims failed: %v", err)
	}
	if Verify(token, secret) {
		t.Fatal("Verify must reject a token with no expiry")
	}
	if claims := decodeClaims(token, secret); claims != nil {
		t.Fatalf("decodeClaims returned claims for a token with no expiry: %+v", claims)
	}
}

func TestSessionValidReadsCookie(t *testing.T) {
	t.Setenv("JWT_SECRET", "session-test-secret")
	t.Setenv("DATA_DIR", t.TempDir())

	token, err := Sign(Secret(), time.Now())
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	if SessionValid(req) {
		t.Error("request without a cookie must not be a valid session")
	}

	req.AddCookie(&http.Cookie{Name: CookieName, Value: token})
	if !SessionValid(req) {
		t.Error("request with a fresh signed cookie should be a valid session")
	}

	bad := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	bad.AddCookie(&http.Cookie{Name: CookieName, Value: token + "tamper"})
	if SessionValid(bad) {
		t.Error("tampered cookie must not validate")
	}
}

func TestLoginLimiterLocksAfterFiveFails(t *testing.T) {
	ResetLoginLimiter()
	const ip = "limiter-test"
	for range 4 {
		if remaining := RecordLoginFail(ip); remaining != 1 && remaining != 2 && remaining != 3 && remaining != 4 {
			t.Fatalf("unexpected remaining count %d", remaining)
		}
		if locked, _ := LoginLocked(ip); locked {
			t.Fatal("bucket must stay unlocked before the 5th failure")
		}
	}
	RecordLoginFail(ip)
	locked, retryAfter := LoginLocked(ip)
	if !locked {
		t.Fatal("bucket must lock on the 5th failure")
	}
	if retryAfter <= 0 {
		t.Error("lock must report a positive retryAfter")
	}
	RecordLoginSuccess(ip)
	if locked, _ := LoginLocked(ip); locked {
		t.Error("success must clear the bucket")
	}
}

func TestCancelLoginAttemptUndoesReservation(t *testing.T) {
	ResetLoginLimiter()
	const ip = "limiter-cancel"
	ReserveLoginAttempt(ip)
	ReserveLoginAttempt(ip)
	if _, _, cancel := ReserveLoginAttemptCancelable(ip); cancel == nil {
		t.Fatal("cancelable reservation must return a cancel func")
	} else {
		cancel()
	}
	if left := LoginAttemptsLeft(ip); left != 3 {
		t.Fatalf("attempts left after cancel = %d, want 3", left)
	}
	// The fifth reservation installs the lock; cancelling must roll that back
	// too, so an infrastructure error on the threshold attempt does not lock
	// the client out.
	ReserveLoginAttempt(ip)
	ReserveLoginAttempt(ip)
	_, _, cancel := ReserveLoginAttemptCancelable(ip)
	cancel()
	if locked, _ := LoginLocked(ip); locked {
		t.Fatal("cancel must remove a lock installed by the cancelled reservation")
	}
	if left := LoginAttemptsLeft(ip); left != 1 {
		t.Fatalf("attempts left after threshold cancel = %d, want 1", left)
	}
	ResetLoginLimiter()
}

func TestCancelLoginAttemptUndoesReservationAfterAnotherRequest(t *testing.T) {
	ResetLoginLimiter()
	const ip = "limiter-cancel-race"
	_, _, cancel := ReserveLoginAttemptCancelable(ip)
	time.Sleep(time.Millisecond) // make the later reservation's lastFail distinct
	ReserveLoginAttempt(ip)
	cancel()
	if left := LoginAttemptsLeft(ip); left != 4 {
		t.Fatalf("attempts left after cancel = %d, want 4", left)
	}
	ResetLoginLimiter()
}

func TestLoginClientIPIgnoresSpoofedHeaders(t *testing.T) {
	ResetLoginLimiter()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.RemoteAddr = "203.0.113.50:12345"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	req.Header.Set("x-9r-real-ip", "203.0.113.9")
	if got := LoginClientIP(req); got != "203.0.113.50" {
		t.Errorf("untrusted peer must use socket IP, got %q", got)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.RemoteAddr = "10.0.0.1:45678"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	t.Setenv("TRUST_PROXY", "true")
	if got := LoginClientIP(req); got != "203.0.113.9" {
		t.Errorf("trusted proxy must read XFF, got %q", got)
	}

	// CF-Connecting-IP takes precedence when present from Cloudflare CIDR under TRUST_PROXY or TRUST_CLOUDFLARE
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.RemoteAddr = "173.245.48.1:45678"
	req.Header.Set("CF-Connecting-IP", "198.51.100.42")
	if got := LoginClientIP(req); got != "198.51.100.42" {
		t.Errorf("expected CF-Connecting-IP 198.51.100.42, got %q", got)
	}

	t.Setenv("TRUST_PROXY", "")
	t.Setenv("TRUST_CLOUDFLARE", "true")
	if got := LoginClientIP(req); got != "198.51.100.42" {
		t.Errorf("expected CF-Connecting-IP under TRUST_CLOUDFLARE, got %q", got)
	}

	// Non-Cloudflare peer must not be trusted for CF-Connecting-IP
	req.RemoteAddr = "10.0.0.1:45678"
	if got := LoginClientIP(req); got != "10.0.0.1" {
		t.Errorf("expected non-CF peer to reject CF-Connecting-IP, got %q", got)
	}
}

func TestLoginClientIP_DirectRemoteAddr(t *testing.T) {
	ResetLoginLimiter()
	t.Setenv("TRUST_PROXY", "")
	t.Setenv("TRUST_CLOUDFLARE", "")
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.RemoteAddr = "172.17.0.1:45678"
	if got := LoginClientIP(req); got != "172.17.0.1" {
		t.Errorf("clean direct request must use remote address host, got %q, want 172.17.0.1", got)
	}
}

func TestTunnelLoginBlocked(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	req.Host = "tunnel.example.com"
	raw := map[string]any{"tunnelUrl": "https://tunnel.example.com"}
	if !TunnelLoginBlocked(req, raw) {
		t.Error("tunnel host must be blocked without explicit access")
	}
	raw["tunnelDashboardAccess"] = true
	if TunnelLoginBlocked(req, raw) {
		t.Error("explicit tunnel access must allow login")
	}
	req.Host = "localhost:20130"
	if TunnelLoginBlocked(req, raw) {
		t.Error("local host must never be tunnel-blocked")
	}
}

func TestCLITokenRoundTrip(t *testing.T) {
	t.Setenv("DATA_DIR", t.TempDir())
	token := CLIToken()
	if token == "" {
		t.Fatal("CLI token must derive")
	}
	if !ValidCLIToken(token) {
		t.Error("derived CLI token must validate")
	}
	if ValidCLIToken("bogus-token-value!!") || ValidCLIToken("") {
		t.Error("arbitrary CLI tokens must not validate")
	}
	if again := CLIToken(); again != token {
		t.Error("CLI token must be stable across calls")
	}
}

func TestCLITokenUnwritableDataDirFailsClosed(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATA_DIR", blocker)

	first, err1 := CLITokenE()
	second, err2 := CLITokenE()
	if err1 == nil || err2 == nil {
		t.Fatalf("expected errors, got %v and %v", err1, err2)
	}
	if first != "" || second != "" {
		t.Fatalf("unpersisted token must be empty, got %q and %q", first, second)
	}
	if CLIToken() != "" {
		t.Fatal("CLIToken must not return an unpersisted secret")
	}
	if ValidCLIToken("0123456789abcdef") {
		t.Fatal("token must not validate when the data dir is unwritable")
	}
}

func TestReadOrCreateHexFileRejectsUnreadableExistingPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := readOrCreateHexFile(path, 16); err == nil {
		t.Fatal("a read error other than not-exist must be reported, not overwritten")
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("existing path was replaced: info=%v err=%v", info, err)
	}
}

func TestReadOrCreateHexFileRejectsEmptyExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readOrCreateHexFile(path, 16); err == nil || !strings.Contains(err.Error(), "remove it to regenerate") {
		t.Fatalf("expected empty-file recovery error, got %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Fatalf("empty file was overwritten with %q", data)
	}
}

func TestReadOrCreateHexFileDanglingSymlinkIsBounded(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "secret")
	if err := os.Symlink(filepath.Join(t.TempDir(), "missing"), path); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if _, err := readOrCreateHexFile(path, 16); err == nil || !strings.Contains(err.Error(), "missing or unreadable") {
		t.Fatalf("expected bounded unreadable-publish error, got %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("staged files left behind: %v", entries)
	}
}

func TestReadOrCreateHexFileConcurrentFirstUseAgrees(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "secret")
	const callers = 64
	got := make([]string, callers)
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], errs[i] = readOrCreateHexFile(path, 16)
		}()
	}
	wg.Wait()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	persisted := strings.TrimSpace(string(data))
	if persisted == "" {
		t.Fatal("no secret was published")
	}
	for i := range callers {
		if errs[i] != nil {
			t.Fatalf("caller %d: %v", i, errs[i])
		}
		if got[i] != persisted {
			t.Fatalf("caller %d got %q, persisted %q", i, got[i], persisted)
		}
	}
}

func TestLoginLimiter_BoundedUnderScan(t *testing.T) {
	ResetLoginLimiter()
	// Simulate a distributed scan: 3x the cap in unique IPs, few fails each.
	for i := 0; i < 3*maxLoginBuckets; i++ {
		ip := "10.9.0." + string(rune('0'+i%10)) + "." + string(rune('0'+(i/10)%10)) + "." + string(rune('0'+(i/100)%10)) + "." + itoa(i)
		RecordLoginFail(ip)
	}
	loginMu.Lock()
	n := len(loginAttempts)
	loginMu.Unlock()
	if n > maxLoginBuckets {
		t.Fatalf("limiter map grew unbounded: %d > cap %d", n, maxLoginBuckets)
	}
	ResetLoginLimiter()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = byte('0' + i%10)
		i /= 10
	}
	return string(b[p:])
}

// TestLogoutRevocationFloor proves the logout revocation (audit B-06): a
// token signed before the floor stops verifying, the re-login right after the
// logout is not refused by its own revocation, and a seed restore keeps the
// floor across a restart.
func TestLogoutRevocationFloor(t *testing.T) {
	old := RevokedBefore()
	t.Cleanup(func() { sessionRevocationFloor.Store(old) })
	sessionRevocationFloor.Store(0)

	token, err := Sign("test-secret", time.Now())
	if err != nil {
		t.Fatalf("Sign failed: %v", err)
	}
	if !Verify(token, "test-secret") {
		t.Fatal("pre-revocation token should verify before any logout")
	}

	// The logout: floor = logout second + 1, so every token signed at or
	// before the logout second is dead.
	logoutAt := time.Now()
	RevokeSessionsAt(logoutAt)
	if Verify(token, "test-secret") {
		t.Error("token issued before the logout must not verify after revocation")
	}

	// A token with no iat cannot prove it was signed after the floor.
	if sessionIssuedAfterFloor(0) {
		t.Error("a token without iat must not survive an active revocation floor")
	}

	// The legitimate re-login (even in the same second as the logout) gets a
	// token clamped above the floor and verifies.
	relogin, err := Sign("test-secret", logoutAt)
	if err != nil {
		t.Fatalf("re-login Sign failed: %v", err)
	}
	if !Verify(relogin, "test-secret") {
		t.Error("re-login token issued after the logout must verify")
	}

	// A fresh process (SeedRevokedBefore from settings) keeps the floor.
	sessionRevocationFloor.Store(0)
	SeedRevokedBefore(logoutAt.Unix() + 1)
	if Verify(token, "test-secret") {
		t.Error("seeded floor must keep the pre-logout token invalid after a restart")
	}
}

// TestTunnelLoginBlockedCanonicalHost pins the Host comparison to canonical
// hostnames: a trailing dot or an IDN spelled in punycode names the same host
// as the configured tunnel URL, so it must not bypass the tunnel gate
// (F-420e284ca2).
func TestTunnelLoginBlockedCanonicalHost(t *testing.T) {
	cases := []struct {
		name       string
		configured string
		host       string
	}{
		{"trailing dot", "https://tunnel.example.com", "tunnel.example.com."},
		{"trailing dot with port", "https://tunnel.example.com", "tunnel.example.com.:443"},
		{"idn in punycode", "https://bücher.example", "xn--bcher-kva.example"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
			req.Host = tc.host
			if !TunnelLoginBlocked(req, map[string]any{"tunnelUrl": tc.configured}) {
				t.Errorf("host %q must be recognised as the configured tunnel host %q", tc.host, tc.configured)
			}
		})
	}
}

// A later config reload that yields no secret (for example a blanked
// jwt-secret file) must not break sessions signed with the startup secret.
func TestSecretKeepsLastValidValue(t *testing.T) {
	lastKnownSecret.Store(nil)
	t.Setenv("JWT_SECRET", "session-test-secret")
	if got := Secret(); got != "session-test-secret" {
		t.Fatalf("Secret() = %q, want the configured secret", got)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "jwt-secret"), []byte("  \n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATA_DIR", dir)
	if got := Secret(); got != "session-test-secret" {
		t.Fatalf("Secret() = %q after the secret disappeared; want the last valid secret", got)
	}
	lastKnownSecret.Store(nil)
}
