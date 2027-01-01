package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRelayTransportRefusesSecretOverPlainHTTP(t *testing.T) {
	tr := RelayTransportWithSecret("http://relay.example/relay", "secret-value", http.DefaultTransport)
	req, _ := http.NewRequest(http.MethodGet, "https://provider.example/v1/models", nil)
	if resp, err := tr.RoundTrip(req); err == nil {
		resp.Body.Close()
		t.Fatal("expected error sending relay secret over http")
	}
}

func TestRelayTransportMapsRelayDenialToError(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-relay-error", "unauthorized")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"Unauthorized relay request"}`)
	}))
	defer srv.Close()

	tr := RelayTransportWithSecret(srv.URL, "secret-value", srv.Client().Transport)
	req, _ := http.NewRequest(http.MethodGet, "https://provider.example/v1/models", nil)
	if resp, err := tr.RoundTrip(req); err == nil {
		resp.Body.Close()
		t.Fatal("expected relay denial to become a transport error")
	}
}

func TestRelayTransportMapsLegacyRelayDenialToError(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error":"Target host is not allowed by this relay"}`)
	}))
	defer srv.Close()

	tr := RelayTransportWithSecret(srv.URL, "secret-value", srv.Client().Transport)
	req, _ := http.NewRequest(http.MethodGet, "https://provider.example/v1/models", nil)
	if resp, err := tr.RoundTrip(req); err == nil {
		resp.Body.Close()
		t.Fatal("expected legacy relay denial to become a transport error")
	}
}

func TestRelayTransportKeepsUpstreamAuthFailureAsResponse(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"error":"invalid api key"}`)
	}))
	defer srv.Close()

	tr := RelayTransportWithSecret(srv.URL, "secret-value", srv.Client().Transport)
	req, _ := http.NewRequest(http.MethodGet, "https://provider.example/v1/models", nil)
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatalf("upstream 401 must stay a response: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestRelayTransportPreservesRelayPathAndQuery(t *testing.T) {
	var gotURI, gotTarget, gotPath, gotSecret string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURI = r.URL.RequestURI()
		gotTarget = r.Header.Get("x-relay-target")
		gotPath = r.Header.Get("x-relay-path")
		gotSecret = r.Header.Get("x-relay-secret")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	tr := RelayTransportWithSecret(strings.TrimSuffix(srv.URL, "/")+"/relay?token=abc", "secret-value", srv.Client().Transport)
	req, _ := http.NewRequest(http.MethodGet, "https://provider.example/v1/chat?q=2", nil)
	resp, err := tr.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	defer resp.Body.Close()
	if gotURI != "/relay?token=abc" {
		t.Fatalf("relay request URI = %q, want /relay?token=abc", gotURI)
	}
	if gotTarget != "https://provider.example" {
		t.Fatalf("x-relay-target = %q", gotTarget)
	}
	if gotPath != "/v1/chat?q=2" {
		t.Fatalf("x-relay-path = %q", gotPath)
	}
	if gotSecret != "secret-value" {
		t.Fatalf("x-relay-secret = %q", gotSecret)
	}
}
