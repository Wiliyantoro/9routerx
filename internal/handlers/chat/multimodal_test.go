// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHandleVideoGet_rejectsUnsafeRequestID pins that an escaped path segment
// cannot rewrite the credential-bearing upstream video URL. ServeMux matches
// on the escaped path but hands PathValue the unescaped segment, so
// "x%3Ffoo=bar" arrives as "x?foo=bar" and "%2e%2e" as "..".
func TestHandleVideoGet_rejectsUnsafeRequestID(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
	}{
		{"query rewrite", "/v1/videos/x%3Ffoo=bar"},
		{"dot segment", "/v1/videos/%2e%2e"},
		{"slash", "/v1/videos/a%2Fb"},
		{"backslash", "/v1/videos/a%5Cb"},
		{"fragment", "/v1/videos/x%23y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := &ChatHandler{Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				t.Error("upstream reached for an invalid video request ID")
				return nil, errors.New("unexpected upstream request")
			})}}
			mux := http.NewServeMux()
			mux.HandleFunc("GET /v1/videos/{id}", h.HandleVideoGet)

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.target, nil))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusBadRequest, rec.Body.String())
			}
		})
	}
}

// TestHandleVideoGet_acceptsPlainRequestID proves a normal ID still passes
// validation: an unknown provider then yields 404 without any network call.
func TestHandleVideoGet_acceptsPlainRequestID(t *testing.T) {
	h := &ChatHandler{Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("upstream reached before provider resolution")
		return nil, errors.New("unexpected upstream request")
	})}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/videos/{id}", h.HandleVideoGet)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/videos/video_abc-123.4?provider=nope", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
