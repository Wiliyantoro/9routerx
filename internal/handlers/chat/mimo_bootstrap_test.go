// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// resetMimoJWT clears the cached JWT for a test and returns a restore func.
func resetMimoJWT(t *testing.T) func() {
	t.Helper()
	mimoJWTMu.Lock()
	oldJWT, oldExp := mimoJWT, mimoJWTExp
	mimoJWT, mimoJWTExp = "", time.Time{}
	mimoJWTMu.Unlock()
	return func() {
		mimoJWTMu.Lock()
		mimoJWT, mimoJWTExp = oldJWT, oldExp
		mimoJWTMu.Unlock()
	}
}

func mimoTestResponse(jwt string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(bytes.NewReader([]byte(`{"jwt":"` + jwt + `"}`))),
	}
}

// A bootstrap fetch must not hold mimoJWTMu: while a fetch is blocked on the
// network, a caller holding a valid cached JWT must still be served promptly.
func TestGetMimoJWTDoesNotHoldLockDuringBootstrap(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })

	var calls atomic.Int32
	oldClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls.Add(1)
		close(started)
		select {
		case <-release:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		return mimoTestResponse("fetched-jwt"), nil
	})}
	t.Cleanup(func() { http.DefaultClient = oldClient })

	restore := resetMimoJWT(t)
	defer restore()

	fetchErr := make(chan error, 1)
	go func() {
		_, err := getMimoJWT(context.Background())
		fetchErr <- err
	}()
	<-started

	if !mimoJWTMu.TryLock() {
		releaseOnce.Do(func() { close(release) })
		t.Fatal("mimoJWTMu is held while the bootstrap fetch is in flight")
	}
	mimoJWT, mimoJWTExp = "cached-jwt", time.Now().Add(time.Hour)
	mimoJWTMu.Unlock()

	got := make(chan string, 1)
	go func() {
		jwt, err := getMimoJWT(context.Background())
		if err != nil {
			got <- "error: " + err.Error()
			return
		}
		got <- jwt
	}()
	select {
	case jwt := <-got:
		if jwt != "cached-jwt" {
			t.Fatalf("getMimoJWT() = %q, want the cached JWT", jwt)
		}
	case <-time.After(2 * time.Second):
		releaseOnce.Do(func() { close(release) })
		t.Fatal("getMimoJWT blocked behind an in-flight bootstrap: the lock is held across the network call")
	}

	releaseOnce.Do(func() { close(release) })
	if err := <-fetchErr; err != nil {
		t.Fatalf("bootstrap fetch: %v", err)
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("bootstrap calls = %d, want 1", n)
	}
}

// A stalled bootstrap must be bounded by mimoBootstrapTimeout even when the
// caller context carries no deadline.
func TestGetMimoJWTBootstrapTimesOut(t *testing.T) {
	oldTimeout := mimoBootstrapTimeout
	mimoBootstrapTimeout = 50 * time.Millisecond
	t.Cleanup(func() { mimoBootstrapTimeout = oldTimeout })

	oldClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if _, ok := req.Context().Deadline(); !ok {
			t.Error("bootstrap request context has no deadline")
			return nil, errors.New("bootstrap request context has no deadline")
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(5 * time.Second):
			return nil, errors.New("bootstrap mock: request context was not canceled within 5s")
		}
	})}
	t.Cleanup(func() { http.DefaultClient = oldClient })

	restore := resetMimoJWT(t)
	defer restore()

	start := time.Now()
	if _, err := getMimoJWT(context.Background()); err == nil {
		t.Fatal("expected the stalled bootstrap to time out")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("bootstrap took %v, want a bounded wait", elapsed)
	}
}

// One caller canceling its wait must not cancel the shared bootstrap for the
// callers still waiting on it.
func TestGetMimoJWTSharedBootstrapSurvivesCanceledCaller(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var startedOnce, releaseOnce sync.Once
	t.Cleanup(func() { releaseOnce.Do(func() { close(release) }) })

	reqCtx := make(chan context.Context, 1)
	oldClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		startedOnce.Do(func() { close(started) })
		reqCtx <- req.Context()
		select {
		case <-release:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		return mimoTestResponse("shared-jwt"), nil
	})}
	t.Cleanup(func() { http.DefaultClient = oldClient })

	restore := resetMimoJWT(t)
	defer restore()

	callerA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	errA := make(chan error, 1)
	go func() {
		_, err := getMimoJWT(callerA)
		errA <- err
	}()
	<-started
	fetchCtx := <-reqCtx

	jwtB := make(chan string, 1)
	errB := make(chan error, 1)
	go func() {
		jwt, err := getMimoJWT(context.Background())
		if err != nil {
			errB <- err
			return
		}
		jwtB <- jwt
	}()

	cancelA()
	select {
	case err := <-errA:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("caller A error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("caller A did not cancel its wait")
	}
	select {
	case <-fetchCtx.Done():
		releaseOnce.Do(func() { close(release) })
		t.Fatal("caller A's cancellation canceled the shared bootstrap request")
	case <-time.After(100 * time.Millisecond):
	}
	releaseOnce.Do(func() { close(release) })

	select {
	case jwt := <-jwtB:
		if jwt != "shared-jwt" {
			t.Fatalf("caller B JWT = %q, want shared-jwt", jwt)
		}
	case err := <-errB:
		t.Fatalf("caller B got %v, want the shared JWT: caller A's cancellation leaked into the shared bootstrap", err)
	case <-time.After(2 * time.Second):
		t.Fatal("caller B did not receive the shared bootstrap result")
	}
}
