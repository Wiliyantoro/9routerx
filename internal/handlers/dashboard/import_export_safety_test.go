// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	"os"
	"strings"
	"testing"
)

// F-04: an empty or foreign payload is refused before any wipe, and a payload
// with a newer format version is refused too.
func TestImportRejectsEmptyAndUnknownPayload(t *testing.T) {
	if err := validateImportPayload(map[string]any{}); err == nil {
		t.Fatal("empty payload must be rejected")
	}
	if err := validateImportPayload(map[string]any{"somethingElse": 1}); err == nil {
		t.Fatal("payload with no recognised section must be rejected")
	}
	if err := validateImportPayload(map[string]any{"format": "other-tool", "settings": map[string]any{}}); err == nil {
		t.Fatal("foreign format marker must be rejected")
	}
	if err := validateImportPayload(map[string]any{"format": "9routerx-export", "version": 99, "settings": map[string]any{}}); err == nil {
		t.Fatal("newer export version must be rejected")
	}
	if err := validateImportPayload(map[string]any{"settings": map[string]any{"requireLogin": true}}); err != nil {
		t.Fatalf("legacy payload with a known section must be accepted: %v", err)
	}
	if err := validateImportPayload(map[string]any{"format": "9routerx-export", "version": 1, "apiKeys": []any{}}); err != nil {
		t.Fatalf("current-format payload rejected: %v", err)
	}
}

// F-04: an import payload without a settings section keeps the live settings
// row instead of wiping it.
func TestImportKeepsLiveSettingsWhenPayloadHasNoSettings(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	ctx := context.Background()
	if err := repo.UpdateSettingsRaw(map[string]any{"requireLogin": true, "fallbackStrategy": "round-robin"}); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	if _, err := h.importDatabase(ctx, map[string]any{
		"providerConnections": []any{map[string]any{"id": "c1", "provider": "openai", "authType": "apikey"}},
	}, false); err != nil {
		t.Fatalf("import without settings: %v", err)
	}
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if raw["requireLogin"] != true || raw["fallbackStrategy"] != "round-robin" {
		t.Fatalf("live settings were wiped by an import without a settings section: %v", raw)
	}
}

// F-07: a malformed limit value is an error, not a silent 0 (= unlimited).
func TestImportRejectsMalformedLimits(t *testing.T) {
	if err := validateImportRows(map[string]any{"apiKeys": []any{map[string]any{"id": "k1", "rateLimitRPM": -5}}}); err == nil {
		t.Fatal("negative rateLimitRPM must be rejected")
	}
	if err := validateImportRows(map[string]any{"apiKeys": []any{map[string]any{"id": "k1", "tokenQuota": "unlimited"}}}); err == nil {
		t.Fatal("string tokenQuota must be rejected")
	}
	if err := validateImportRows(map[string]any{"apiKeys": []any{map[string]any{"id": "k1", "rateLimitRPM": float64(60)}}}); err != nil {
		t.Fatalf("valid limit rejected: %v", err)
	}
}

// F-07: the report counts accepted / skipped / duplicate rows per section.
func TestImportReportCountsSkippedAndDuplicates(t *testing.T) {
	report := importReport(map[string]any{
		"apiKeys": []any{
			map[string]any{"id": "k1"},
			map[string]any{"id": "k1"},
			map[string]any{"id": ""},
			"not-an-object",
		},
	})
	secs, _ := report["sections"].(map[string]any)
	ak, _ := secs["apiKeys"].(map[string]int)
	if ak["accepted"] != 2 || ak["skipped"] != 2 || ak["duplicates"] != 1 {
		t.Fatalf("apiKeys section counts = %v, want accepted 2 skipped 2 duplicates 1", ak)
	}
}

// M-03 / F-06: the export is a marked config export that carries no TOTP or
// tunnel/Tailscale secret.
func TestExportStripsTOTPAndTunnelSecretsAndCarriesMarker(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	if err := repo.UpdateSettingsRaw(map[string]any{
		"totp":             map[string]any{"enabled": true, "secret": "JBSWY3DPEHPK3PXP", "backupCodes": []any{"hash"}},
		"tunnelToken":      "tunnel-secret-token",
		"tunnelCfApiToken": "cf-api-secret",
		"tailscaleAuthKey": "ts-secret-key",
		"requireLogin":     true,
	}); err != nil {
		t.Fatalf("seed secrets: %v", err)
	}
	exp, err := h.exportDatabase(context.Background())
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if exp.Format != "9routerx-export" || exp.Version != 1 || exp.Kind != "config-export" {
		t.Fatalf("marker = %q/%d/%q", exp.Format, exp.Version, exp.Kind)
	}
	for _, key := range []string{"totp", "tunnelToken", "tunnelCfApiToken", "tailscaleAuthKey"} {
		if _, ok := exp.Settings[key]; ok {
			t.Errorf("export carries %s", key)
		}
	}
	if exp.Settings["requireLogin"] != true {
		t.Error("export lost requireLogin")
	}
	if len(exp.Excluded) == 0 {
		t.Error("export Excluded list is empty")
	}
}

// F-04: a real import takes a VACUUM INTO snapshot first and reports its path.
func TestPreImportSnapshotCreatesFile(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	h := NewDashboardHandler(repo)
	path, err := h.preImportSnapshot(context.Background())
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	defer func() { _ = os.Remove(path) }()
	if fi, err := os.Stat(path); err != nil || fi.Size() == 0 {
		t.Fatalf("snapshot file missing/empty: %v", err)
	}
	if !strings.Contains(path, "pre-import-") {
		t.Errorf("snapshot path = %s, want a pre-import-* name", path)
	}
}
