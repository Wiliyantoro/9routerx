// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/constants"
)

type mimoCountingBody struct {
	r io.Reader
	n *int64
}

func (c mimoCountingBody) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	*c.n += int64(n)
	return n, err
}

func (c mimoCountingBody) Close() error { return nil }

// The auth-failure retry reuses the same *http.Request. The first Do drains
// req.Body, so without resetting it from req.GetBody the retry sends an empty
// payload while ContentLength still advertises the original length.
func TestMimoFreeRetryReplaysRequestBody(t *testing.T) {
	var bodies [][]byte
	h := NewChatHandler(nil)
	h.Client = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got, _ := io.ReadAll(r.Body)
		bodies = append(bodies, got)
		status := http.StatusOK
		if len(bodies) == 1 {
			status = http.StatusUnauthorized
		}
		return &http.Response{
			StatusCode: status,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
		}, nil
	})}

	oldClient := http.DefaultClient
	http.DefaultClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"jwt":"fresh-jwt"}`)),
		}, nil
	})}
	t.Cleanup(func() { http.DefaultClient = oldClient })

	mimoJWTMu.Lock()
	oldJWT, oldExp := mimoJWT, mimoJWTExp
	mimoJWT, mimoJWTExp = "test-jwt", time.Now().Add(time.Hour)
	mimoJWTMu.Unlock()
	t.Cleanup(func() {
		mimoJWTMu.Lock()
		mimoJWT, mimoJWTExp = oldJWT, oldExp
		mimoJWTMu.Unlock()
	})

	if err := h.MimoFreeChat(context.Background(), httptest.NewRecorder(), []byte(`{"model":"m","messages":[]}`), false, nil); err != nil {
		t.Fatalf("MimoFreeChat: %v", err)
	}
	if len(bodies) != 2 {
		t.Fatalf("upstream calls = %d, want 2 (initial + retry)", len(bodies))
	}
	if len(bodies[0]) == 0 {
		t.Fatal("first attempt sent an empty body")
	}
	if !bytes.Equal(bodies[0], bodies[1]) {
		t.Fatalf("retry body = %q, want the same payload as the first attempt %q", bodies[1], bodies[0])
	}
}

// The MiMo lanes buffer upstream bodies, so each read must stop at the
// package's upstream cap instead of trusting the peer's Content-Length.
func TestMimoUpstreamReadsAreBounded(t *testing.T) {
	oversized := int(constants.MaxUpstreamBodyBytes) * 2

	t.Run("non-200 body", func(t *testing.T) {
		var read int64
		h := NewChatHandler(nil)
		h.Client = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Header:     make(http.Header),
				Body:       mimoCountingBody{r: bytes.NewReader(bytes.Repeat([]byte("e"), oversized)), n: &read},
			}, nil
		})}
		mimoJWTMu.Lock()
		oldJWT, oldExp := mimoJWT, mimoJWTExp
		mimoJWT, mimoJWTExp = "test-jwt", time.Now().Add(time.Hour)
		mimoJWTMu.Unlock()
		t.Cleanup(func() {
			mimoJWTMu.Lock()
			mimoJWT, mimoJWTExp = oldJWT, oldExp
			mimoJWTMu.Unlock()
		})
		if err := h.MimoFreeChat(context.Background(), httptest.NewRecorder(), []byte(`{"model":"m","messages":[]}`), false, nil); err == nil {
			t.Fatal("expected an upstream error")
		}
		if read >= int64(oversized) {
			t.Fatalf("buffered the whole %d-byte error body, want a bounded read", oversized)
		}
	})

	t.Run("bootstrap body", func(t *testing.T) {
		var read int64
		payload := []byte(`{"jwt":"` + strings.Repeat("j", oversized) + `"}`)
		oldClient := http.DefaultClient
		http.DefaultClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       mimoCountingBody{r: bytes.NewReader(payload), n: &read},
			}, nil
		})}
		t.Cleanup(func() { http.DefaultClient = oldClient })
		mimoJWTMu.Lock()
		oldJWT, oldExp := mimoJWT, mimoJWTExp
		mimoJWT, mimoJWTExp = "", time.Time{}
		mimoJWTMu.Unlock()
		t.Cleanup(func() {
			mimoJWTMu.Lock()
			mimoJWT, mimoJWTExp = oldJWT, oldExp
			mimoJWTMu.Unlock()
		})
		if _, err := getMimoJWT(context.Background()); err == nil {
			t.Error("expected the oversized bootstrap body to be an error")
		}
		if read >= int64(len(payload)) {
			t.Fatalf("buffered the whole %d-byte bootstrap body, want a bounded read", len(payload))
		}
	})
}
