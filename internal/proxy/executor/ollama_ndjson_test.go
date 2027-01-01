// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy"
)

func TestForwardOllamaNDJSONRelayedAsSent(t *testing.T) {
	ndjson := "{\"model\":\"llama3\",\"message\":{\"role\":\"assistant\",\"content\":\"hi\"},\"done\":false}\n" +
		"{\"model\":\"llama3\",\"message\":{\"role\":\"assistant\",\"content\":\"\"},\"done\":true}\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ndjsonContentType)
		_, _ = w.Write([]byte(ndjson))
	}))
	defer server.Close()

	cfg := providers.KnownProviders["ollama"]
	cfg.BaseURL = server.URL + "/api/chat"
	var logBuf bytes.Buffer
	rec := httptest.NewRecorder()
	err := ForwardOpenAI(rec, &Request{
		Ctx:         proxy.WithAllowLoopback(t.Context()),
		Client:      server.Client(),
		Config:      &cfg,
		Body:        []byte(`{"model":"llama3","messages":[{"role":"user","content":"hi"}],"stream":true}`),
		Provider:    "ollama",
		IsStream:    true,
		ResponseBuf: &logBuf,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != ndjsonContentType {
		t.Fatalf("Content-Type = %q, want %q", got, ndjsonContentType)
	}
	if rec.Body.String() != ndjson {
		t.Fatalf("body = %q, want the upstream NDJSON unchanged", rec.Body.String())
	}
	if logBuf.String() != ndjson {
		t.Fatalf("log buffer = %q, want the upstream NDJSON", logBuf.String())
	}
}

func TestForwardNonOllamaNDJSONStillFailsOver(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ndjsonContentType)
		_, _ = w.Write([]byte("{\"message\":{\"content\":\"hi\"}}\n{\"done\":true}\n"))
	}))
	defer server.Close()

	cfg := providers.KnownProviders["atlara"]
	cfg.BaseURL = server.URL + "/v1/chat/completions"
	rec := httptest.NewRecorder()
	err := ForwardOpenAI(rec, &Request{
		Ctx:      proxy.WithAllowLoopback(t.Context()),
		Client:   server.Client(),
		Config:   &cfg,
		Body:     []byte(`{"model":"x","messages":[],"stream":true}`),
		Provider: "atlara",
		IsStream: true,
	})
	if err == nil {
		t.Fatal("NDJSON from a non-Ollama provider must fail, not pass as a completion")
	}
}
