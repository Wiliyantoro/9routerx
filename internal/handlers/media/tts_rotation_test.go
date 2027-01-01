package media

import (
	"encoding/base64"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// A fallback-classified upstream error must rotate to the next connection
// instead of ending the request with done=true on the first account.
func TestForwardNvidiaTTS_RotatesOnFallbackError(t *testing.T) {
	h, repo, modelInfo, _, req := setupNvidiaTTS(t)

	var firstHits, secondHits atomic.Int32
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		firstHits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("service unavailable"))
	}))
	defer first.Close()

	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		secondHits.Add(1)
		w.Header().Set("Content-Type", "audio/wav")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("RIFF"))
	}))
	defer second.Close()

	firstData, err := json.Marshal(map[string]any{"apiKey": "test-nv-key", "baseUrl": first.URL})
	if err != nil {
		t.Fatalf("marshal first connection data: %v", err)
	}
	if _, err := repo.RawDB().Exec(`UPDATE providerConnections SET data = ? WHERE id = 'conn-nv'`, string(firstData)); err != nil {
		t.Fatalf("point first connection at failing upstream: %v", err)
	}
	secondData, err := json.Marshal(map[string]any{"apiKey": "test-nv-key", "baseUrl": second.URL})
	if err != nil {
		t.Fatalf("marshal second connection data: %v", err)
	}
	if _, err := repo.RawDB().Exec(`INSERT INTO providerConnections
		(id, provider, authType, name, priority, isActive, data, createdAt, updatedAt)
		VALUES ('conn-nv-2', 'nvidia', 'apikey', 'Nvidia Fallback', 2, 1, ?, '2026-07-18T00:00:00Z', '2026-07-18T00:00:00Z')`,
		string(secondData)); err != nil {
		t.Fatalf("seed fallback connection: %v", err)
	}

	rec := httptest.NewRecorder()
	h.forwardNvidiaTTS(rec, req, []byte(`{}`), modelInfo, "hello", "alloy", "json")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 after rotating to the second connection, got %d body=%q", rec.Code, rec.Body.String())
	}
	if firstHits.Load() != 1 || secondHits.Load() != 1 {
		t.Fatalf("expected first and fallback upstream to each get one request, got first=%d second=%d",
			firstHits.Load(), secondHits.Load())
	}
	var got struct {
		Format string `json:"format"`
		Audio  string `json:"audio"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	audio, err := base64.StdEncoding.DecodeString(got.Audio)
	if err != nil {
		t.Fatalf("decode audio: %v", err)
	}
	if got.Format != "wav" || string(audio) != "RIFF" {
		t.Fatalf("unexpected fallback audio format=%q audio=%q", got.Format, string(audio))
	}
	if locked, err := repo.IsConnectionModelLocked("conn-nv", "fastpitch/alloy"); err != nil || !locked {
		t.Fatalf("expected first connection to stay locked after fallback, locked=%v err=%v", locked, err)
	}
}
