// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHandleConnectClientDryRunStructuredValue pins that a container edit is
// never echoed. Droid's ValueJSON merges the user's other provider entries,
// apiKey fields included, so a dry run that printed it would disclose both the
// request credential and credentials already on disk.
func TestHandleConnectClientDryRunStructuredValue(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(database)

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	target := filepath.Join(home, ".factory", "settings.json")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	const diskKey = "sk-on-disk-other-provider"
	original := []byte(`{"customModels":[{"id":"other","model":"m","index":0,"baseUrl":"http://other.example/v1","apiKey":"` + diskKey + `"}]}`)
	if err := os.WriteFile(target, original, 0o600); err != nil {
		t.Fatal(err)
	}

	const sentKey = "sk-sent-to-dashboard"
	payload := `{"client":"droid","baseUrl":"http://127.0.0.1:20128","apiKey":"` + sentKey + `","model":"m","dryRun":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/cli-tools/connect", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, secret := range []string{diskKey, sentKey} {
		if strings.Contains(body, secret) {
			t.Errorf("dry run response leaks %q: %s", secret, body)
		}
	}

	var got struct {
		Edits []struct {
			KeyPath string `json:"keyPath"`
			Value   string `json:"value"`
		} `json:"edits"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v (body = %s)", err, body)
	}
	found := false
	for _, e := range got.Edits {
		if e.KeyPath == "customModels" {
			found = true
			if e.Value != "" {
				t.Errorf("structured edit value = %q, want empty", e.Value)
			}
		}
	}
	if !found {
		t.Errorf("edits = %s, want the customModels container edit", body)
	}
}
