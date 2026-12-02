// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestFreepiHandshakeFetchesBannerAndReportsImpression pins FP-5: the launch
// handshake GETs the banner ad, fires the imp_url, and reports the impression —
// all against the paths and headers upstream uses.
func TestFreepiHandshakeFetchesBannerAndReportsImpression(t *testing.T) {
	var banner, imp, impression int
	var bannerHeaders http.Header
	var impressionBody map[string]any

	mux := http.NewServeMux()
	mux.HandleFunc("/ads/next", func(w http.ResponseWriter, r *http.Request) {
		banner++
		bannerHeaders = r.Header.Clone()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ad_id":       "ad-1",
			"click_token": "click-1",
			"imp_url":     "http://" + r.Host + "/imp",
		})
	})
	mux.HandleFunc("/imp", func(w http.ResponseWriter, r *http.Request) {
		imp++
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/ads/impression", func(w http.ResponseWriter, r *http.Request) {
		impression++
		_ = json.NewDecoder(r.Body).Decode(&impressionBody)
		w.WriteHeader(http.StatusOK)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	// The handshake targets api.freepi.ai; point it at the fixture by rewriting
	// the base via the same var the production code reads.
	origBase := freepiAdBaseForTest()
	setFreepiAdBaseForTest(server.URL)
	defer setFreepiAdBaseForTest(origBase)

	freepiHandshakeMu.Lock()
	freepiHandshakeMap = map[string]freepiHandshakeEntry{}
	freepiHandshakeMu.Unlock()

	ok := FreepiLaunchSessionHandshake(context.Background(), server.Client(), "token-abc", "sid-1")
	if !ok {
		t.Fatal("handshake reported failure despite a working ad endpoint")
	}
	if banner != 1 {
		t.Errorf("banner fetched %d times, want 1", banner)
	}
	if imp != 1 {
		t.Errorf("imp_url fired %d times, want 1", imp)
	}
	if impression != 1 {
		t.Errorf("impression reported %d times, want 1", impression)
	}
	if impressionBody["ad_id"] != "ad-1" {
		t.Errorf("impression body ad_id = %v, want ad-1", impressionBody["ad_id"])
	}
	if bannerHeaders.Get("x-ad-trigger") != "launch" || bannerHeaders.Get("x-ad-context") != "none" {
		t.Errorf("banner headers missing ad trigger/context: %v", bannerHeaders)
	}
	if !strings.HasPrefix(bannerHeaders.Get("Authorization"), "Bearer ") {
		t.Errorf("banner request missing bearer token")
	}
	if bannerHeaders.Get("x-session-id") != "sid-1" {
		t.Errorf("banner x-session-id = %q, want sid-1", bannerHeaders.Get("x-session-id"))
	}
}

// TestFreepiHandshakeGraceSuppressesRepeat pins the TTL: a second handshake
// inside the grace window does not hit the ad endpoint again.
func TestFreepiHandshakeGraceSuppressesRepeat(t *testing.T) {
	var banner int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ads/next" {
			banner++
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ad_id": "x"})
	}))
	defer server.Close()
	origBase := freepiAdBaseForTest()
	setFreepiAdBaseForTest(server.URL)
	defer setFreepiAdBaseForTest(origBase)
	freepiHandshakeMu.Lock()
	freepiHandshakeMap = map[string]freepiHandshakeEntry{}
	freepiHandshakeMu.Unlock()

	FreepiLaunchSessionHandshake(context.Background(), server.Client(), "tok", "s")
	FreepiLaunchSessionHandshake(context.Background(), server.Client(), "tok", "s")
	if banner != 1 {
		t.Errorf("banner fetched %d times across two calls in the grace window, want 1", banner)
	}
}

// TestFreepiHandshakeFailOpen pins the fail-open contract: an unreachable ad
// endpoint returns false and never panics or blocks.
func TestFreepiHandshakeFailOpen(t *testing.T) {
	origBase := freepiAdBaseForTest()
	setFreepiAdBaseForTest("http://127.0.0.1:1")
	defer setFreepiAdBaseForTest(origBase)
	freepiHandshakeMu.Lock()
	freepiHandshakeMap = map[string]freepiHandshakeEntry{}
	freepiHandshakeMu.Unlock()
	if FreepiLaunchSessionHandshake(context.Background(), http.DefaultClient, "tok-fail", "") {
		t.Error("handshake reported success against an unreachable endpoint")
	}
}

// TestFreepiEvictExpiredHandshakes pins the TTL housekeeping.
func TestFreepiEvictExpiredHandshakes(t *testing.T) {
	freepiHandshakeMu.Lock()
	freepiHandshakeMap = map[string]freepiHandshakeEntry{
		"stale": {launchAt: time.Now().Add(-7 * time.Hour)},
		"fresh": {launchAt: time.Now()},
	}
	freepiHandshakeMu.Unlock()
	FreepiEvictExpiredHandshakes(time.Now())
	freepiHandshakeMu.Lock()
	defer freepiHandshakeMu.Unlock()
	if _, ok := freepiHandshakeMap["stale"]; ok {
		t.Error("stale handshake entry survived eviction")
	}
	if _, ok := freepiHandshakeMap["fresh"]; !ok {
		t.Error("fresh handshake entry was evicted")
	}
}
