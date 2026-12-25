// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package auth

import (
	"net/http"
	"net/netip"
	"strings"

	"github.com/yanstd888/9routerx/internal/config"
)

// TrustedDashboardHost reports whether the request's Host header names a host
// the dashboard may be served on (H-04, DNS-rebinding guard). Allowed:
//   - any IP literal (loopback or LAN — the Host a local client or an IP-based
//     deployment sends),
//   - localhost and *.localhost,
//   - the configured listen hostname (HOST / BIND_ADDR),
//   - a configured tunnel / Tailscale hostname (tunnelUrl, tunnelCustomDomain,
//     tailscaleUrl, or the live tunnel state host).
//
// Any other name — the attacker's domain in a DNS-rebinding attack — is
// refused. The check is applied at the login routes so a rebound page cannot
// obtain a session cookie for its own origin; the tunnel helper is reused so a
// hostname the tunnel actually serves is recognised.
func TrustedDashboardHost(r *http.Request, raw map[string]any) bool {
	host := canonicalHost(r.Host)
	if host == "" {
		return false
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if cfgHost := canonicalHost(config.LoadConfig().Host); cfgHost != "" && cfgHost == host {
		return true
	}
	return TunnelHost(r, raw)
}
