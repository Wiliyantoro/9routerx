// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy"
)

func TestForwardNodecode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("upstream path = %q, want /v1/chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer fixture-key" {
			t.Errorf("Authorization = %q, want Bearer fixture-key", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), `"model":"nodecode-cyber-v1"`) {
			t.Errorf("upstream body lost the model: %s", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"fixture","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"fixture-ok"}}]}`)
	}))
	defer server.Close()

	cfg := providers.KnownProviders["nodecode"]
	cfg.BaseURL = server.URL + "/v1/chat/completions"
	rec := httptest.NewRecorder()
	err := ForwardOpenAI(rec, &Request{
		Ctx:      proxy.WithAllowLoopback(t.Context()),
		Client:   server.Client(),
		Config:   &cfg,
		APIKey:   "fixture-key",
		Body:     []byte(`{"model":"nodecode-cyber-v1","messages":[{"role":"user","content":"hello"}]}`),
		Provider: "nodecode",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "fixture-ok") {
		t.Fatalf("response did not reach the client: %s", rec.Body.String())
	}
}
