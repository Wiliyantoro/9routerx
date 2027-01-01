// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package media

import (
	"bytes"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/handlers/chat"
)

func TestResolveGeminiImageInput(t *testing.T) {
	dataURI := "data:image/webp;base64,QUJD"
	part := resolveGeminiImageInput(dataURI)
	if part == nil {
		t.Fatal("data URI rejected")
	}
	inline := part["inlineData"].(map[string]string)
	if inline["mimeType"] != "image/webp" || inline["data"] != "QUJD" {
		t.Errorf("inlineData = %v", inline)
	}

	bare := strings.Repeat("QUJDREVG", 20)
	part = resolveGeminiImageInput(bare)
	if part == nil {
		t.Fatal("bare base64 rejected")
	}
	if part["inlineData"].(map[string]string)["mimeType"] != "image/png" {
		t.Errorf("bare base64 mime = %v", part)
	}

	for _, rejected := range []string{"", "https://example.com/x.png", "short"} {
		if resolveGeminiImageInput(rejected) != nil {
			t.Errorf("input %q should not become a part", rejected)
		}
	}
}

func TestGeminiQuotaResetSeconds(t *testing.T) {
	future := time.Now().Add(90 * time.Second).UTC().Format(time.RFC3339)
	body := []byte(`{"error":{"code":429,"details":[{"metadata":{"quotaResetTimeStamp":"` + future + `"}}]}}`)
	sec, ok := geminiQuotaResetSeconds(body)
	if !ok || sec < 60 || sec > 95 {
		t.Errorf("quota reset = %d/%v, want ~90s", sec, ok)
	}

	past := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	if _, ok := geminiQuotaResetSeconds([]byte(`{"error":{"details":[{"metadata":{"quotaResetTimeStamp":"` + past + `"}}]}}`)); ok {
		t.Error("past reset accepted")
	}
	if _, ok := geminiQuotaResetSeconds([]byte(`{"error":{}}`)); ok {
		t.Error("missing reset accepted")
	}
}

func TestGeminiImageNoConnection(t *testing.T) {
	repo, cleanup := setupMediaTestDB(t)
	t.Cleanup(cleanup)
	h := NewMediaHandler(repo, nil, chat.NewChatHandler(repo))

	body := []byte(`{"prompt":"a cat"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/images/generations", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	err := h.handleGeminiImage(rec, req, body, &chat.ModelInfo{Provider: "gemini", Model: "gemini-3.1-flash-image"})
	if err == nil {
		t.Fatal("no active connection accepted")
	}
	if !strings.Contains(err.Error(), "no active connection for gemini") {
		t.Errorf("error = %q, want no active connection", err)
	}
	if strings.Contains(err.Error(), "%!w") {
		t.Errorf("error wraps a nil cause: %q", err)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("failure wrote a success body: %q", rec.Body.String())
	}
}

func TestGeminiImageResponseBody(t *testing.T) {
	raw := []byte(`{"candidates":[{"content":{"parts":[
		{"text":"here you go"},
		{"inlineData":{"mimeType":"image/png","data":"QUJD"}}
	]}}]}`)
	out, err := geminiImageResponseBody(raw, "a cat")
	if err != nil {
		t.Fatalf("format: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("output not JSON: %v", err)
	}
	data := m["data"].([]any)
	if len(data) != 1 || data[0].(map[string]any)["b64_json"] != "QUJD" {
		t.Errorf("images = %v", data)
	}

	if _, err := geminiImageResponseBody([]byte(`{"candidates":[{"content":{"parts":[{"text":"no image"}]}}]}`), "p"); err == nil {
		t.Error("image-less response accepted")
	}
}
