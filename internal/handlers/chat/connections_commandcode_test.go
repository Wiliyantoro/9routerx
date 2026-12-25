package chat

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy/executor"
)

const (
	staleCommandCodeVersion = "1.88.0"
	ownerCommandCodeVersion = "1.97.0"
	testCommandCodeVersion  = "1.99.9"
)

func TestCommandcodeResolvedVersionHeader(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		version  string
		stored   map[string]string
		want     string
	}{
		{name: "live environment overrides registry", provider: "commandcode", version: testCommandCodeVersion, want: testCommandCodeVersion},
		{name: "floor without override", provider: "commandcode", want: providers.CommandCodeCLIVersionDefault},
		{name: "migrates stale lower case header", provider: "commandcode", version: testCommandCodeVersion, stored: map[string]string{"x-command-code-version": staleCommandCodeVersion}, want: testCommandCodeVersion},
		{name: "migrates mixed case for alias", provider: "cmc", version: testCommandCodeVersion, stored: map[string]string{"X-Command-Code-Version": staleCommandCodeVersion}, want: testCommandCodeVersion},
		{name: "owner override wins", provider: "commandcode", version: testCommandCodeVersion, stored: map[string]string{"X-COMMAND-CODE-VERSION": ownerCommandCodeVersion}, want: ownerCommandCodeVersion},
		{name: "only exact stale value migrates", provider: "commandcode", stored: map[string]string{"x-command-code-version": " " + staleCommandCodeVersion}, want: staleCommandCodeVersion},
		{name: "unrelated override preserved", provider: "commandcode", stored: map[string]string{"X-Test-Label": "preserved"}, want: providers.CommandCodeCLIVersionDefault},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("COMMAND_CODE_VERSION", tt.version)
			t.Setenv("COMMAND_CODE_VERSION_AUTO", "false")
			t.Setenv("COMMANDCODE_GOAT_FEED_AUTO", "false")
			database, cleanup := setupChatTestDB(t)
			defer cleanup()
			repo := db.NewRepo(database)
			if tt.stored != nil {
				if err := repo.SetProviderOverride("commandcode", &db.ProviderOverrides{Headers: tt.stored}); err != nil {
					t.Fatal(err)
				}
			}
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("x-command-code-version")
				if v := r.Header.Get("X-Test-Label"); v != tt.stored["X-Test-Label"] {
					t.Errorf("unrelated header = %q", v)
				}
				w.Header().Set("Content-Type", "application/x-ndjson")
				_, _ = w.Write([]byte(`{"type":"text-delta","text":"ok"}` + "\n" + `{"type":"finish","finishReason":"stop"}` + "\n"))
			}))
			defer srv.Close()
			h := &ChatHandler{Repo: repo}
			cfg, err := h.getProviderConfig(tt.provider, &ConnectionData{BaseURL: srv.URL})
			if err != nil {
				t.Fatal(err)
			}
			cfg.BaseURL = srv.URL
			err = executor.ForwardCommandcode(httptest.NewRecorder(), &executor.Request{
				Client: srv.Client(), Config: cfg,
				Body: []byte(`{"model":"deepseek-v4","messages":[{"role":"user","content":"hi"}]}`),
			})
			if err != nil {
				t.Fatalf("forward: %v", err)
			}
			if got != tt.want {
				t.Errorf("outbound version = %q, want %q", got, tt.want)
			}
			stored, err := repo.GetProviderOverride("commandcode")
			if err != nil {
				t.Fatal(err)
			}
			for k, want := range tt.stored {
				if stored == nil || stored.Headers[k] != want {
					t.Errorf("stored header %s changed", k)
				}
			}
		})
	}
}

func TestCommandcodeStaleOverrideIsProviderScoped(t *testing.T) {
	database, cleanup := setupChatTestDB(t)
	defer cleanup()
	repo := db.NewRepo(database)
	h := &ChatHandler{Repo: repo}
	tests := []struct {
		name     string
		provider string
	}{
		{name: "unknown node", provider: "custom-node"},
		{name: "provider API lane", provider: "command-code"},
		{name: "goat lane", provider: "commandcode-goat"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := repo.SetProviderOverride(tt.provider, &db.ProviderOverrides{Headers: map[string]string{"x-command-code-version": staleCommandCodeVersion}}); err != nil {
				t.Fatal(err)
			}
			cfg := h.applyProviderOverrides(tt.provider, &providers.ProviderConfig{})
			if got := cfg.StaticHeaders["x-command-code-version"]; got != staleCommandCodeVersion {
				t.Errorf("unrelated provider override changed to %q", got)
			}
		})
	}
}
