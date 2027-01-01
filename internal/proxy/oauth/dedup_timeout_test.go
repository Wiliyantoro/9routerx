package oauth

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

// CCE-03: a refresh that never answers is bounded by refreshTimeout and the
// error is shared with the waiters; the lock is released for the next caller.
func TestDedupRefreshTimesOut(t *testing.T) {
	prev := refreshTimeout
	refreshTimeout = 30 * time.Millisecond
	t.Cleanup(func() { refreshTimeout = prev })

	calls := 0
	blocking := func(ctx context.Context) (*TokenResult, error) {
		calls++
		<-ctx.Done()
		return nil, ctx.Err()
	}
	start := time.Now()
	_, err := DedupRefresh(context.Background(), "openai", "old-token", true, blocking)
	if err == nil {
		t.Fatal("DedupRefresh returned nil error for a hung refresh")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("refresh took %v, want bounded by the timeout", time.Since(start))
	}
	// The flight is over: a later refresh runs again instead of joining a dead
	// flight forever.
	if _, err := DedupRefresh(context.Background(), "openai", "old-token", true, func(context.Context) (*TokenResult, error) {
		return &TokenResult{AccessToken: "fresh"}, nil
	}); err != nil {
		t.Fatalf("second refresh: %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1 (second call must not hit the blocking fn)", calls)
	}
}

// CCE-03: refreshHTTPClient gives the streaming client (Timeout 0) a bounded
// timeout for token refreshes.
func TestRefreshHTTPClientBoundsTimeout(t *testing.T) {
	if got := refreshHTTPClient(nil); got == nil || got.Timeout <= 0 {
		t.Fatalf("refreshHTTPClient(nil) = %+v, want a bounded client", got)
	}
	zero := &http.Client{Timeout: 0}
	if got := refreshHTTPClient(zero); got.Timeout <= 0 {
		t.Fatalf("refreshHTTPClient(Timeout 0).Timeout = %v, want > 0", got.Timeout)
	}
	bounded := &http.Client{Timeout: 5 * time.Second}
	if got := refreshHTTPClient(bounded); got != bounded {
		t.Fatal("refreshHTTPClient replaced a client that already had a timeout")
	}
}
