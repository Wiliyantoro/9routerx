// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxy

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
	"time"
)

// TestAddrCacheHitMissExpiry pins the DNS cache contract: a successful lookup
// is reused for the full TTL, an error is reused only for the short error TTL,
// and both are re-resolved once their entry expires.
func TestAddrCacheHitMissExpiry(t *testing.T) {
	now := time.Unix(1000, 0)
	calls := 0
	resolve := func(context.Context, string) (string, error) {
		calls++
		return "1.2.3.4", nil
	}
	c := &addrCache{
		entries: map[string]addrCacheEntry{},
		ttl:     45 * time.Second,
		errTTL:  3 * time.Second,
		now:     func() time.Time { return now },
		resolve: resolve,
	}
	for i := 0; i < 3; i++ {
		got, err := c.get(context.Background(), "public.example")
		if err != nil || got != "1.2.3.4" {
			t.Fatalf("lookup %d = (%q, %v)", i, got, err)
		}
	}
	if calls != 1 {
		t.Fatalf("successful lookup called resolver %d times, want 1", calls)
	}
	now = now.Add(44 * time.Second)
	if _, err := c.get(context.Background(), "public.example"); err != nil || calls != 1 {
		t.Fatalf("inside TTL: err=%v calls=%d", err, calls)
	}
	now = now.Add(2 * time.Second)
	if _, err := c.get(context.Background(), "public.example"); err != nil || calls != 2 {
		t.Fatalf("after TTL: err=%v calls=%d", err, calls)
	}
}

func TestAddrCacheErrorTTL(t *testing.T) {
	now := time.Unix(2000, 0)
	calls := 0
	resolve := func(context.Context, string) (string, error) {
		calls++
		return "", errors.New("lookup failed")
	}
	c := &addrCache{
		entries: map[string]addrCacheEntry{},
		ttl:     45 * time.Second,
		errTTL:  3 * time.Second,
		now:     func() time.Time { return now },
		resolve: resolve,
	}
	if _, err := c.get(context.Background(), "bad.example"); err == nil {
		t.Fatal("first lookup should fail")
	}
	now = now.Add(2 * time.Second)
	if _, err := c.get(context.Background(), "bad.example"); err == nil || calls != 1 {
		t.Fatalf("inside error TTL: err=%v calls=%d", err, calls)
	}
	now = now.Add(2 * time.Second)
	if _, err := c.get(context.Background(), "bad.example"); err == nil || calls != 2 {
		t.Fatalf("after error TTL: err=%v calls=%d", err, calls)
	}
}

// TestSafeDialerCachedDNSStillBlocked proves the cache cannot bypass the SSRF
// guard: a hostname the fake resolver maps to loopback must still be refused
// by ControlContext before a connection is made.
func TestSafeDialerCachedDNSStillBlocked(t *testing.T) {
	cache := &addrCache{
		entries: map[string]addrCacheEntry{},
		ttl:     45 * time.Second,
		errTTL:  3 * time.Second,
		now:     time.Now,
		resolve: func(context.Context, string) (string, error) { return "127.0.0.1", nil },
	}
	d := newSafeDialerForProxyWithCache(nil, cache)
	conn, err := d.DialContext(context.Background(), "tcp", "blocked.example:54321")
	if conn != nil {
		_ = conn.Close()
		t.Fatal("connection to loopback through cached DNS was not refused")
	}
	if !errors.Is(err, ErrSSRFBlocked) {
		t.Fatalf("dial error = %v, want ErrSSRFBlocked", err)
	}
}

// TestSafeDialerCachedDNSLiteralSkipsResolver keeps literal addresses on the
// original path so a hostname cache can never rewrite a caller's literal.
func TestSafeDialerCachedDNSLiteralSkipsResolver(t *testing.T) {
	called := false
	cache := &addrCache{
		entries: map[string]addrCacheEntry{},
		ttl:     45 * time.Second,
		errTTL:  3 * time.Second,
		now:     time.Now,
		resolve: func(context.Context, string) (string, error) { called = true; return "1.2.3.4", nil },
	}
	d := newSafeDialerForProxyWithCache(nil, cache)
	_, err := d.DialContext(context.Background(), "tcp", "127.0.0.1:54321")
	if !errors.Is(err, ErrSSRFBlocked) {
		t.Fatalf("literal dial error = %v, want ErrSSRFBlocked", err)
	}
	if called {
		t.Fatal("resolver was called for a literal address")
	}
}

// Compile-time guard: the dialer's ControlContext signature must stay intact.
var _ func(context.Context, string, string, syscall.RawConn) error = (&net.Dialer{}).ControlContext
