// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/keikey"
)

// Dashboard access tokens (N5 RBAC): operator-minted bearer credentials that
// carry one scope — admin, write or read — and are enforced by the dashboard
// gates per route and method, failing closed. A presented token that is
// unknown, revoked or out of scope never degrades to the anonymous or
// no-login path; the gate answers 401 (unknown/revoked) or 403 (out of
// scope) and stops there.
//
// admin grants everything a dashboard session does, the always-protected and
// destructive surfaces included. write covers the management API but not the
// surfaces that hand out secrets or tear the install down. read is GET-only
// observability, refused outright on anything else — the fail-closed rule
// the task names: a read token can never write, no matter the route.

const DashboardAccessTokenHeader = "x-9r-access-token"

// tokenResolutionTTL bounds how long a resolved token stays trusted. A
// revocation takes up to this long to bite in a live process; Argon2id is
// far too heavy to pay on every dashboard poll, so the trade is explicit.
const tokenResolutionTTL = 30 * time.Second

type resolvedToken struct {
	scope    string
	expireAt time.Time
}

var (
	tokenCacheMu sync.Mutex
	tokenCache   = map[string]resolvedToken{}
)

// adminOnlyDashboardPaths are the surfaces a non-admin scope never reaches:
// the destructive and secret-material surfaces the always-protected list and
// the export endpoints cover. Everything else in the management API is in
// scope for write, and its GETs for read.
var adminOnlyDashboardPaths = map[string]bool{
	PasswordHeaderCarriesOwnAuth:    true, // the backup download hands out the whole database
	"/api/settings/database/import": true,
	// The auto-backup actions create the same export and can push it to a
	// remote destination the caller sets, then restore or delete snapshots:
	// a write token that can retarget it turns itself into the database
	// export it is refused.
	"/api/settings/auto-backup": true,
}

// isSecretMaterialRead matches the reads that hand out credentials: the key
// list carries plaintext for legacy rows, the provider export hands out
// upstream keys, and a proxy pool URL can embed userinfo (user:password).
// A read is admin-only; a write to those same routes is already refused to
// the read scope by the method check.
func isSecretMaterialRead(method, path string) bool {
	if method != http.MethodGet {
		return false
	}
	if path == "/api/keys" || path == "/api/proxy-pools" || isExportKeysPath(path) {
		return true
	}
	// H-02: the tunnel status and the settings blob repopulate the dashboard
	// forms with tunnelToken / cfApiToken / tailscaleAuthKey in clear. A scoped
	// token is not the operator sitting at the form, so both reads are
	// admin-only.
	if path == "/api/tunnel/status" || path == "/api/settings" ||
		path == "/api/settings/history" || strings.HasPrefix(path, "/api/settings/history/") {
		return true
	}
	// AZ-09: provider header overrides are returned raw and may carry custom
	// credential headers (x-api-key, api-key).
	if strings.HasPrefix(path, "/api/providers/") && strings.HasSuffix(path, "/overrides") {
		return true
	}
	// AZ-05: content-bearing reads — stored prompt/response bodies, operational
	// logs, audit/security trails, distilled memories and the usage export.
	switch {
	case strings.HasPrefix(path, "/api/usage/request-details"),
		path == "/api/usage/export",
		strings.HasPrefix(path, "/api/translator/console-logs"),
		path == "/api/audit" || strings.HasPrefix(path, "/api/audit/"),
		path == "/api/security-log" || strings.HasPrefix(path, "/api/security-log/"),
		path == "/api/security-logs" || strings.HasPrefix(path, "/api/security-logs/"),
		strings.HasPrefix(path, "/api/sessions/memories"):
		return true
	}
	return false
}

// isAdminOnlyRoute is the allowlist for the admin scope: host-control, auth
// and secret surfaces that a write token may not reach even though they are
// not in the always-protected list (M-01, H-01, H-03, AZ-03, AZ-04, AZ-05).
// Every rule is additive; a route that matches nothing keeps the historical
// write/read behaviour.
func isAdminOnlyRoute(method, path string) bool {
	if adminOnlyDashboardPaths[path] {
		return true
	}
	// H-01: replacing or disabling the second factor is admin's alone; the
	// status read stays open.
	if strings.HasPrefix(path, "/api/totp/") && path != "/api/totp/status" {
		return true
	}
	// H-03 / AZ-03: history snapshots carry auth material and rollback restores
	// it, bypassing the admin guard on PUT /api/settings.
	if path == "/api/settings/history" || strings.HasPrefix(path, "/api/settings/history/") {
		return true
	}
	// AZ-04: rotating the vault master key re-wraps every DEK to a caller-chosen key.
	if path == "/api/vault/rotate" {
		return true
	}
	// M-01: tunnel and Tailscale control publishes the gateway and runs remote
	// install scripts.
	switch path {
	case "/api/tunnel/enable", "/api/tunnel/disable",
		"/api/tunnel/tailscale-install", "/api/tunnel/tailscale-enable",
		"/api/tunnel/tailscale-disable", "/api/tunnel/repair-origin":
		return true
	}
	// M-01 / AZ-06: Headroom management starts and stops a host process,
	// pip-installs extras and proxies to the local Headroom service. Status and
	// the extras list (GET) stay observable.
	if strings.HasPrefix(path, "/headroom/") || strings.HasPrefix(path, "/api/headroom/") {
		rest := strings.TrimPrefix(path, "/api")
		if rest == "/headroom/status" || (rest == "/headroom/extras" && method == http.MethodGet) {
			return false
		}
		return true
	}
	// M-01: CLI tool config writers touch files in the operator's home.
	if strings.HasPrefix(path, "/api/cli-tools/") && method != http.MethodGet {
		return true
	}
	// M-01: OAuth imports read or exchange credentials; auto-import is also
	// always-protected (AZ-01).
	if strings.HasPrefix(path, "/api/oauth/") &&
		(strings.HasSuffix(path, "/import") || strings.HasSuffix(path, "/bulk-import") || strings.HasSuffix(path, "/auto-import")) {
		return true
	}
	// M-01: jailbreak import fetches remote content, proxy-pool deploy writes a
	// relay carrying stored credentials.
	if path == "/api/jailbreak/import" || path == "/api/jailbreak/upload" {
		return true
	}
	if strings.HasPrefix(path, "/api/proxy-pools/") && strings.HasSuffix(path, "-deploy") {
		return true
	}
	// M-05: dashboard-triggered outbound fetch/proxy surfaces.
	switch path {
	case "/api/settings/proxy-test", "/api/providers/validate",
		"/api/provider-nodes/validate", "/api/providers/suggested-models":
		return true
	}
	// AZ-05: a write token must not erase evidence or change log verbosity.
	if method != http.MethodGet {
		if path == "/api/security-log" || path == "/api/security-logs" ||
			strings.HasPrefix(path, "/api/translator/console-logs") {
			return true
		}
	}
	return false
}

// isSideEffectGETPath matches GET routes that change state, spend stored
// credentials or trigger outbound work (AZ-06). Read scope is refused on them
// and cookie sessions have to pass the CSRF origin check like any write.
func isSideEffectGETPath(path string) bool {
	if strings.HasPrefix(path, "/api/oauth/") &&
		(strings.HasSuffix(path, "/authorize") || strings.HasSuffix(path, "/poll-status")) {
		return true
	}
	switch path {
	case "/api/notifications/scan", "/api/providers/suggested-models", "/api/doctor", "/api/update/check":
		return true
	}
	if strings.HasPrefix(path, "/headroom/proxy") || strings.HasPrefix(path, "/api/headroom/proxy") {
		return true
	}
	// Provider model lists and TTS voices dial upstream with stored credentials.
	if strings.HasPrefix(path, "/api/providers/") && strings.HasSuffix(path, "/models") {
		return true
	}
	if strings.HasPrefix(path, "/api/media-providers/tts/") && strings.HasSuffix(path, "/voices") {
		return true
	}
	// GET /api/usage/{connectionId} fetches quota from upstream and may refresh
	// a token; the named read endpoints under the same prefix are pure reads.
	const usagePrefix = "/api/usage/"
	if strings.HasPrefix(path, usagePrefix) {
		rest := strings.TrimPrefix(path, usagePrefix)
		if rest != "" && !strings.Contains(rest, "/") {
			switch rest {
			case "dashboard", "export", "providers", "stream", "stats", "provider-error-rates", "request-details":
			default:
				return true
			}
		}
	}
	return false
}

// isSecretMaterialWrite matches the non-GET routes that answer with provider
// credentials read out of a browser session: import-chrome and browser-login
// return cookies and localStorage tokens, and renew-deepseek returns a fresh
// user token and cookie. They are the POST siblings of isSecretMaterialRead,
// so a write token that may manage the install still cannot lift the
// operator's upstream sessions.
func isSecretMaterialWrite(path string) bool {
	if strings.HasPrefix(path, "/api/providers/") &&
		(strings.HasSuffix(path, "/browser-login") || strings.HasSuffix(path, "/import-chrome")) {
		return true
	}
	return strings.HasPrefix(path, "/api/connections/") && strings.HasSuffix(path, "/renew-deepseek")
}

// AccessTokenScope resolves the presented access token to its scope. The
// second return is false when no token header is present, when the token is
// unknown, or when it has been revoked.
func AccessTokenScope(repo *db.Repo, r *http.Request) (string, bool) {
	plaintext := r.Header.Get(DashboardAccessTokenHeader)
	if plaintext == "" || repo == nil {
		return "", false
	}
	lookup := lookupFor(plaintext)
	tokenCacheMu.Lock()
	if hit, ok := tokenCache[lookup]; ok && time.Now().Before(hit.expireAt) {
		tokenCacheMu.Unlock()
		return hit.scope, true
	}
	tokenCacheMu.Unlock()

	tok, err := repo.ResolveDashboardToken(r.Context(), plaintext)
	if err != nil || tok == nil {
		return "", false
	}
	tokenCacheMu.Lock()
	// Bound the cache the same way the ledger does: past the cap, drop it
	// wholesale rather than grow. Dashboard tokens number in the single
	// digits on any real install.
	if len(tokenCache) >= 256 {
		tokenCache = map[string]resolvedToken{}
	}
	tokenCache[lookup] = resolvedToken{scope: tok.Scope, expireAt: time.Now().Add(tokenResolutionTTL)}
	tokenCacheMu.Unlock()
	return tok.Scope, true
}

// InvalidateDashboardTokenCache drops the resolution cache, so a revocation
// (or a mint) takes effect immediately on the instance that did it. Tests
// use it too.
func InvalidateDashboardTokenCache() {
	tokenCacheMu.Lock()
	tokenCache = map[string]resolvedToken{}
	tokenCacheMu.Unlock()
}

// lookupFor hashes the presented plaintext for the cache key. The plaintext
// itself must never sit in a process-wide map; the fast hash is the same one
// the row is indexed by, reused so the cache key cannot collide across
// token generations.
func lookupFor(plaintext string) string {
	return keikey.LookupHash(plaintext)
}

// AccessTokenScopeAllows reports whether the scope may proceed on this
// method and path. The unknown scope is denied, which is the fail-closed
// default: a scope the gate does not know is a scope that grants nothing.
func AccessTokenScopeAllows(scope, method, path string) bool {
	switch scope {
	case db.DashboardTokenScopeAdmin:
		return true
	case db.DashboardTokenScopeWrite:
		if isSecretMaterialRead(method, path) || isSecretMaterialWrite(path) {
			return false
		}
		if isAdminOnlyRoute(method, path) {
			return false
		}
		return !IsAlwaysProtectedPath(path) && !isExportKeysPath(path)
	case db.DashboardTokenScopeRead:
		if method != http.MethodGet {
			// Fail-closed for write: a read token answers 403 before the
			// route's handler runs, whatever the route is.
			return false
		}
		if isOAuthProxyControlPath(path) || isSideEffectGETPath(path) {
			// These GETs bind or release a loopback listener, register the
			// caller's state, or otherwise act like a write: not the
			// observability a read token is for.
			return false
		}
		if isSecretMaterialRead(method, path) || isSecretMaterialWrite(path) {
			return false
		}
		if isAdminOnlyRoute(method, path) {
			return false
		}
		return !IsAlwaysProtectedPath(path) && !isExportKeysPath(path)
	}
	return false
}

// isExportKeysPath matches the provider key export — the one templated route
// that hands out upstream credentials.
func isExportKeysPath(path string) bool {
	const suffix = "/export-keys"
	return len(path) > len(suffix) && path[len(path)-len(suffix):] == suffix
}

// requireDashboardAccessToken is the shared gate body: when the request
// carries an access token, its scope decides everything and the response is
// final — including serving next on the allowed path, because falling back
// to the caller's session check would turn a valid token into a 401. Returns
// false only when the request has no token at all, in which case the caller's
// own credential checks run as before.
func requireDashboardAccessToken(repo *db.Repo, w http.ResponseWriter, r *http.Request, adminOnly bool, next http.Handler) bool {
	if r.Header.Get(DashboardAccessTokenHeader) == "" {
		return false
	}
	scope, ok := AccessTokenScope(repo, r)
	if !ok {
		handlerutil.WriteJSONError(w, http.StatusUnauthorized, "Unauthorized: invalid access token")
		return true
	}
	if adminOnly && scope != db.DashboardTokenScopeAdmin {
		handlerutil.WriteJSONErrorCode(w, http.StatusForbidden, "forbidden", "Admin scope required")
		return true
	}
	if !AccessTokenScopeAllows(scope, r.Method, r.URL.Path) {
		handlerutil.WriteJSONErrorCode(w, http.StatusForbidden, "forbidden", "Token scope does not allow this route")
		return true
	}
	next.ServeHTTP(w, r)
	return true
}
