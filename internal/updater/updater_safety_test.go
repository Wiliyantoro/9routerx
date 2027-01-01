package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestContentRangeMatches(t *testing.T) {
	cases := []struct {
		header string
		offset int64
		want   bool
	}{
		{"bytes 100-199/200", 100, true},
		{"bytes 0-9/10", 5, false},
		{"", 5, false},
		{"items 5-9/10", 5, false},
		{"bytes */200", 5, false},
		{"bytes 5-9/*", 5, true},
		{"BYTES 5-9/10", 5, true},
	}
	for _, tc := range cases {
		if got := contentRangeMatches(tc.header, tc.offset); got != tc.want {
			t.Errorf("contentRangeMatches(%q, %d) = %v, want %v", tc.header, tc.offset, got, tc.want)
		}
	}
}

// F-10: PerformSelfUpdate refuses a target version that is not newer than the
// running binary (the check no longer depends on the caller), and the explicit
// override still allows it.
func TestPerformSelfUpdateRefusesDowngrade(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	t.Setenv("ROUTER_ALLOW_UPDATE_DOWNGRADE", "")
	payload := targetExecutablePayload(t, 4096)
	archive := updateAssetTarGz(t, payload)
	stub := stubRunningBinary(t, []byte("ORIGINAL_RUNNING_BINARY"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archive)
	}))
	defer server.Close()

	url := server.URL + "/download/v1.0.0/9routerx_linux_amd64.tar.gz"
	err := PerformSelfUpdate(url, ComputeSHA256(payload))
	if err == nil || !strings.Contains(err.Error(), "not newer") {
		t.Fatalf("downgrade err = %v, want a not-newer refusal", err)
	}
	if got, _ := os.ReadFile(stub); string(got) != "ORIGINAL_RUNNING_BINARY" {
		t.Fatal("a refused downgrade modified the binary")
	}

	t.Setenv("ROUTER_ALLOW_UPDATE_DOWNGRADE", "1")
	if err := PerformSelfUpdate(url, ComputeSHA256(payload)); err != nil {
		t.Fatalf("override install: %v", err)
	}
	if got, _ := os.ReadFile(stub); string(got) != string(payload) {
		t.Fatal("override install did not replace the binary")
	}
}

// F-09: the .old fallback can be restored over the active path.
func TestRestoreOldBinary(t *testing.T) {
	dir := t.TempDir()
	execPath := filepath.Join(dir, "9routerx")
	if err := os.WriteFile(execPath, []byte("new"), 0o755); err != nil {
		t.Fatalf("write new: %v", err)
	}
	if err := os.WriteFile(execPath+".old", []byte("old"), 0o755); err != nil {
		t.Fatalf("write old: %v", err)
	}
	if !restoreOldBinary(execPath) {
		t.Fatal("restoreOldBinary returned false")
	}
	if got, _ := os.ReadFile(execPath); string(got) != "old" {
		t.Fatalf("binary = %q, want old", got)
	}
	if _, err := os.Stat(execPath + ".old"); !os.IsNotExist(err) {
		t.Fatal(".old still present after restore")
	}
}

// F-09: the health gate reports unhealthy when nothing answers /health within
// the timeout.
func TestWaitForReplacementHealthTimesOut(t *testing.T) {
	t.Setenv("PORT", "1")
	prev := updateHealthGateTimeout
	updateHealthGateTimeout = 80 * time.Millisecond
	t.Cleanup(func() { updateHealthGateTimeout = prev })
	if waitForReplacementHealth() {
		t.Fatal("health gate reported healthy with nothing listening on port 1")
	}
}

// F-10: a 206 answering a different range is refused and the part file is
// truncated so the retry starts from zero.
func TestResumeRangeMismatchTruncatesPart(t *testing.T) {
	t.Setenv("ALLOW_PRIVATE_NETWORKING", "true")
	part := filepath.Join(t.TempDir(), "asset.part")
	if err := os.WriteFile(part, []byte("0123456789"), 0o644); err != nil {
		t.Fatalf("seed part: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Range", "bytes 0-4/20")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("abcde"))
	}))
	defer srv.Close()
	if err := downloadAssetAttempt(context.Background(), srv.Client(), srv.URL+"/asset", part); err == nil {
		t.Fatal("a 206 with a mismatched Content-Range was accepted")
	}
	if fi, err := os.Stat(part); err != nil || fi.Size() != 0 {
		t.Fatalf("part file after range mismatch = %v (err %v), want truncated to 0", fi, err)
	}
}
