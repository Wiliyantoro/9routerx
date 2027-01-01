// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/yanstd888/9routerx/internal/constants"
	"github.com/yanstd888/9routerx/internal/proxy"
)

// probeRelayTarget is the upstream a relay pool fronts: the origin to dial and
// the path the relay should forward to.
type probeRelayTarget struct {
	origin string // scheme://host of the provider, e.g. https://api.openai.com
	path   string // provider path, e.g. /v1/models
}

// splitRelayTarget separates a provider URL the way the relay expects: the relay
// gets the origin in x-relay-target and the path in x-relay-path, and is itself
// dialed at its own host.
func splitRelayTarget(rawURL string) (probeRelayTarget, bool) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return probeRelayTarget{}, false
	}
	path := parsed.Path
	if path == "" {
		path = "/"
	}
	if parsed.RawQuery != "" {
		path += "?" + parsed.RawQuery
	}
	return probeRelayTarget{origin: parsed.Scheme + "://" + parsed.Host, path: path}, true
}

// newProbeRelayClient builds the client a dashboard probe uses to reach an
// upstream through an edge relay pool (vercel/cloudflare/deno).
//
// probeHTTPClient used to return a nil client for those pools, so the probe ran
// straight at the provider from the host's own IP. That misreports the setup
// twice over: it can pass while production traffic through the relay fails, and
// it can fail while the relay path is healthy — and it publishes the operator's
// egress IP on the very request they ran to confirm a proxy was in place.
//
// It never returns nil. An unusable relay URL (or an explicitly malformed
// upstream URL) yields a client whose transport always fails, marked so the probe
// cannot replay the request directly: a nil return would be replaced by
// defaultProbeClient and send the stored credential from the host.
func newProbeRelayClient(relayURL, upstreamURL, secret string) *http.Client {
	relay, err := url.Parse(strings.TrimSpace(relayURL))
	if err != nil || relay.Host == "" || (relay.Scheme != "http" && relay.Scheme != "https") {
		return probeRelayErrorClient(errors.New("relay: invalid url"))
	}
	// The relay function verifies x-relay-secret, so it must never travel in
	// clear text: production RelayTransportWithSecret refuses the same way.
	if secret != "" && relay.Scheme != "https" {
		return probeRelayErrorClient(fmt.Errorf("relay: refusing to send secret over %q", relay.Scheme))
	}
	target, ok := splitRelayTarget(upstreamURL)
	if strings.TrimSpace(upstreamURL) != "" && !ok {
		return probeRelayErrorClient(errors.New("relay: invalid upstream url"))
	}
	return proxy.ForbidDirectReplay(&http.Client{
		Timeout:       connectionProbeTimeout,
		CheckRedirect: probeRedirectPolicy,
		Transport: &probeRelayRoundTripper{
			// Its own transport with Proxy unset: the relay host is dialed
			// directly, and an ambient HTTP_PROXY must not intercept it.
			base:   constants.DefaultHTTPTransportConfig.NewTransport(),
			relay:  relay,
			target: target,
			secret: secret,
		},
	})
}

// probeRelayErrorClient is the fail-closed client for an unusable relay target:
// marked as an assigned egress path, so connectionProbeDo surfaces the error
// instead of replaying the probe over the direct client.
func probeRelayErrorClient(err error) *http.Client {
	return proxy.ForbidDirectReplay(&http.Client{
		Timeout:   connectionProbeTimeout,
		Transport: probeRelayErrorTransport{err: err},
	})
}

type probeRelayErrorTransport struct{ err error }

func (t probeRelayErrorTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, t.err
}

// probeRelayRoundTripper redirects each outbound probe at the relay host and
// names the real destination in headers, which is exactly what the chat
// pipeline does for a relayed connection.
type probeRelayRoundTripper struct {
	base   http.RoundTripper
	relay  *url.URL
	target probeRelayTarget
	secret string
}

func (t *probeRelayRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}

	target, ok := splitRelayTarget(req.URL.String())
	if !ok {
		target = t.target
	}
	if target.origin == "" {
		return nil, errors.New("relay: request has no usable target")
	}

	relayed := req.Clone(req.Context())
	relayed.URL.Scheme = t.relay.Scheme
	relayed.URL.Host = t.relay.Host
	// The relay serves many upstreams; the provider path belongs in the header,
	// not in the URL the relay is asked for. The relay's own path stays: a
	// Netlify deployment lives at /.netlify/functions/relay, and asking it for
	// "/" would miss the function (or hit a default page with a false 2xx).
	relayed.URL.Path = t.relay.Path
	relayed.URL.RawPath = t.relay.RawPath
	relayed.URL.RawQuery = t.relay.RawQuery
	relayed.Host = t.relay.Host
	relayed.RequestURI = ""
	relayed.Header.Set("x-relay-target", target.origin)
	relayed.Header.Set("x-relay-path", target.path)
	if t.secret != "" {
		relayed.Header.Set("x-relay-secret", t.secret)
	}
	return base.RoundTrip(relayed)
}
