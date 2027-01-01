// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The Settings → Response Watermark card saves through PUT /api/settings with
// watermarkText / watermarkEnabled. This pins the round trip the card depends
// on: the write lands in the settings blob, GET returns both fields so a
// reload re-hydrates the card, and the middleware's reader sees the new text.
func TestHandleUpdateSettings_WatermarkRoundTrip(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	put := func(body string) int {
		req := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := put(`{"watermarkText":"Acme - https://acme.example","watermarkEnabled":true}`); code != http.StatusOK {
		t.Fatalf("save watermark: status = %d, want 200", code)
	}
	enabled, text, _ := repo.GetWatermarkConfig()
	if !enabled || text != "Acme - https://acme.example" {
		t.Fatalf("GetWatermarkConfig = (%v, %q), want (true, %q)", enabled, text, "Acme - https://acme.example")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("GET /api/settings is not JSON: %v", err)
	}
	if got["watermarkText"] != "Acme - https://acme.example" {
		t.Fatalf("GET watermarkText = %v, want the saved text", got["watermarkText"])
	}
	if got["watermarkEnabled"] != true {
		t.Fatalf("GET watermarkEnabled = %v, want true", got["watermarkEnabled"])
	}

	// Flipping the toggle keeps the text: the card sends both fields, and a
	// partial save must not wipe the text.
	if code := put(`{"watermarkEnabled":false}`); code != http.StatusOK {
		t.Fatalf("disable watermark: status = %d, want 200", code)
	}
	enabled, text, _ = repo.GetWatermarkConfig()
	if enabled || text != "Acme - https://acme.example" {
		t.Fatalf("after disable GetWatermarkConfig = (%v, %q), want (false, kept text)", enabled, text)
	}
}
