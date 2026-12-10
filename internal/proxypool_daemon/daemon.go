// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxypool_daemon

import (
	"context"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Candidate is one parsed proxy entry from a feed.
type Candidate struct {
	// Addr is the normalized "http://host:port" spelling used as the dedupe key.
	Addr string
}

// ParseFeedLine turns one raw feed line into a Candidate, or "" when the line
// carries no usable proxy. It accepts "ip:port", "user:pass@ip:port", and full
// URL lines (the scheme is honored if present, defaulted to http otherwise).
// Comments (#...) and blanks are skipped.
func ParseFeedLine(raw string) string {
	entry := strings.TrimSpace(raw)
	if entry == "" || strings.HasPrefix(entry, "#") {
		return ""
	}
	// Drop trailing punctuation a list line may carry.
	entry = strings.Trim(entry, ",;")
	if entry == "" {
		return ""
	}
	if !strings.Contains(entry, "://") {
		entry = "http://" + entry
	}
	parsed, err := url.Parse(entry)
	if err != nil || parsed.Host == "" {
		return ""
	}
	// A host with no port is not a usable proxy.
	if _, _, err := net.SplitHostPort(parsed.Host); err != nil {
		return ""
	}
	return entry
}

// TCBDialer performs a short TCP precheck. A proxy that cannot even accept a
// connection is not worth an HTTP probe.
type TCPDialer interface {
	// Dial reports whether host:port accepts a TCP connection within timeout.
	Dial(ctx context.Context, addr string, timeout time.Duration) bool
}

// HTTPProber probes a proxy with a real HTTP request through it.
type HTTPProber interface {
	// Probe reports whether the proxy forwarded a request successfully.
	Probe(ctx context.Context, proxyURL string) bool
}

// Config controls one harvest cycle. Zero values are inert.
type Config struct {
	// Target is how many alive proxies to keep in the pool before stopping.
	Target int
	// Feeds are the remote list URLs scraped each cycle.
	Feeds []string
	// MaxFeedBytes caps one feed fetch (a 4.95 MB hostile feed motivated this).
	MaxFeedBytes int64
	// TCPTimeout bounds one TCP precheck.
	TCPTimeout time.Duration
}

// Defaults shared with the handler's harvest path.
const (
	DefaultMaxFeedBytes = 320 * 1024
	DefaultTCPTimeout   = 1 * time.Second
	DefaultTarget       = 5
)

// FeedFetcher fetches one feed URL, capped at maxBytes. Injected so tests need
// no network.
type FeedFetcher interface {
	Fetch(ctx context.Context, feedURL string, maxBytes int64) ([]byte, error)
}

// Sink receives proxies that passed both checks.
type Sink interface {
	// Add stores one alive proxy; it reports whether the pool accepted it
	// (i.e. it was not already present).
	Add(ctx context.Context, addr string) (added bool, err error)
}

// Cycle runs one harvest: fetch every feed, parse, dedupe, TCP precheck, HTTP
// probe, and add survivors until Target is reached. It returns how many were
// added. A fetch error on one feed is skipped (the others still run); a nil
// fetcher/dialer/prober/sink makes the cycle a no-op so a half-wired daemon
// cannot panic.
func Cycle(ctx context.Context, cfg Config, fetcher FeedFetcher, dialer TCPDialer, prober HTTPProber, sink Sink) int {
	if fetcher == nil || dialer == nil || prober == nil || sink == nil {
		return 0
	}
	maxBytes := cfg.MaxFeedBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxFeedBytes
	}
	tcpTimeout := cfg.TCPTimeout
	if tcpTimeout <= 0 {
		tcpTimeout = DefaultTCPTimeout
	}
	target := cfg.Target
	if target <= 0 {
		target = DefaultTarget
	}

	// Collect candidates across feeds, deduped by normalized address.
	seen := map[string]bool{}
	var candidates []string
	for _, feed := range cfg.Feeds {
		body, err := fetcher.Fetch(ctx, feed, maxBytes)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(body), "\n") {
			addr := ParseFeedLine(line)
			if addr == "" || seen[addr] {
				continue
			}
			seen[addr] = true
			candidates = append(candidates, addr)
		}
	}

	// TCP precheck concurrently, then probe survivors in order until target.
	alive := tcpPrecheck(ctx, dialer, candidates, tcpTimeout)
	added := 0
	for _, addr := range alive {
		if added >= target {
			break
		}
		if ctx.Err() != nil {
			break
		}
		if !prober.Probe(ctx, addr) {
			continue
		}
		ok, err := sink.Add(ctx, addr)
		if err == nil && ok {
			added++
		}
	}
	return added
}

// tcpPrecheck runs the TCP precheck over candidates concurrently and returns
// the survivors in input order (stable), so probing stays deterministic.
func tcpPrecheck(ctx context.Context, dialer TCPDialer, candidates []string, timeout time.Duration) []string {
	if len(candidates) == 0 {
		return nil
	}
	ok := make([]bool, len(candidates))
	const workers = 32
	var wg sync.WaitGroup
	jobs := make(chan int)
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			for i := range jobs {
				parsed, err := url.Parse(candidates[i])
				if err != nil || parsed.Host == "" {
					continue
				}
				ok[i] = dialer.Dial(ctx, parsed.Host, timeout)
			}
		}()
	}
	for i := range candidates {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	var out []string
	for i, good := range ok {
		if good {
			out = append(out, candidates[i])
		}
	}
	return out
}
