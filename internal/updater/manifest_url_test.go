package updater

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// SC-02: a manifest that advertises a newer version but points downloadUrls at
// another tag is refused instead of offering the old binary as the update.
func TestCheckManifestRejectsMismatchedDownloadURL(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	body := fmt.Sprintf(`{
	  "latestVersion": "99.0.0",
	  "downloadUrls": {"linux_amd64": "https://example.invalid/releases/download/v1.0.0/9routerx-linux-amd64"},
	  "sha256s": {"linux_amd64": "%s"},
	  "releaseNotes": "x"
	}`, strings.Repeat("a", 64))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	if _, err := checkManifest(context.Background(), srv.URL); err == nil {
		t.Fatal("checkManifest accepted a manifest whose downloadUrls point at v1.0.0 while advertising 99.0.0")
	}
	// A consistent manifest still parses.
	good := strings.ReplaceAll(body, "99.0.0", "1.0.0")
	good = strings.ReplaceAll(good, "v1.0.0", "v1.0.0")
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(good))
	}))
	defer srv2.Close()
	if _, err := checkManifest(context.Background(), srv2.URL); err != nil {
		t.Fatalf("checkManifest rejected a consistent manifest: %v", err)
	}
}
