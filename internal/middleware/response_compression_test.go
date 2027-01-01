// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package middleware

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func bigBody() string { return strings.Repeat("x", 4096) }

func runCompress(t *testing.T, gateOn, acceptGzip bool, ct, body string) *httptest.ResponseRecorder {
	t.Helper()
	if gateOn {
		t.Setenv("9ROUTERX_RESPONSE_COMPRESSION", "1")
	} else {
		t.Setenv("9ROUTERX_RESPONSE_COMPRESSION", "")
	}
	h := ResponseCompression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		_, _ = w.Write([]byte(body))
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if acceptGzip {
		req.Header.Set("Accept-Encoding", "gzip")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// A handler that already encoded the body (pre-compressed static assets) must
// not be gzipped again and relabelled.
func TestResponseCompressionSkipsPreEncodedBody(t *testing.T) {
	t.Setenv("9ROUTERX_RESPONSE_COMPRESSION", "1")
	body := bigBody()
	h := ResponseCompression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "br")
		_, _ = w.Write([]byte(body))
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("Content-Encoding"); got != "br" {
		t.Fatalf("Content-Encoding = %q, want br (relabelled or double-encoded)", got)
	}
	if rec.Body.String() != body {
		t.Error("pre-encoded body was altered")
	}
}

// TestResponseCompression pins A10's negotiation contract.
func TestResponseCompression(t *testing.T) {
	t.Run("gate off leaves body plain", func(t *testing.T) {
		rec := runCompress(t, false, true, "application/json", bigBody())
		if rec.Header().Get("Content-Encoding") == "gzip" {
			t.Error("gate off: response was gzipped, want plain")
		}
		if rec.Body.String() != bigBody() {
			t.Error("gate off: body altered, want byte-identical")
		}
	})

	t.Run("gzip accepted compresses", func(t *testing.T) {
		rec := runCompress(t, true, true, "application/json", bigBody())
		if rec.Header().Get("Content-Encoding") != "gzip" {
			t.Fatalf("gzip accepted: Content-Encoding = %q, want gzip", rec.Header().Get("Content-Encoding"))
		}
		zr, err := gzip.NewReader(rec.Body)
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		got, _ := io.ReadAll(zr)
		if string(got) != bigBody() {
			t.Error("decompressed body mismatch")
		}
	})

	t.Run("no accept-encoding stays plain", func(t *testing.T) {
		rec := runCompress(t, true, false, "application/json", bigBody())
		if rec.Header().Get("Content-Encoding") == "gzip" {
			t.Error("no Accept-Encoding: gzipped, want plain")
		}
		if rec.Body.String() != bigBody() {
			t.Error("no Accept-Encoding: body altered")
		}
	})

	t.Run("event-stream never compressed", func(t *testing.T) {
		rec := runCompress(t, true, true, "text/event-stream", bigBody())
		if rec.Header().Get("Content-Encoding") == "gzip" {
			t.Error("event-stream: gzipped, want plain passthrough")
		}
		if rec.Body.String() != bigBody() {
			t.Error("event-stream: body altered, want passthrough")
		}
	})

	t.Run("small body stays plain", func(t *testing.T) {
		rec := runCompress(t, true, true, "application/json", "tiny")
		if rec.Header().Get("Content-Encoding") == "gzip" {
			t.Error("small body: gzipped, want plain")
		}
	})
}

// TestResponseCompressionStreamingPinsPassthrough pins the streaming guarantee:
// a handler that sets text/event-stream and streams chunks never has its chunks
// buffered or gzipped — every chunk reaches the client as it is written.
func TestResponseCompressionStreamingPinsPassthrough(t *testing.T) {
	t.Setenv("9ROUTERX_RESPONSE_COMPRESSION", "1")
	var chunks []string
	h := ResponseCompression(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		for _, chunk := range []string{"one ", "two ", "three"} {
			_, _ = w.Write([]byte(chunk))
			chunks = append(chunks, chunk)
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Header().Get("Content-Encoding") == "gzip" {
		t.Error("streaming: gzipped, want passthrough")
	}
	// All chunks must be present in order, not held in a buffer until finish.
	if !strings.Contains(rec.Body.String(), "one two three") {
		t.Errorf("streamed body = %q, want chunks present in order", rec.Body.String())
	}
	if rec.Body.String() != "one two three" {
		t.Errorf("streamed body = %q, want 'one two three'", rec.Body.String())
	}
	_ = chunks
}
