// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package providers_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// TestM5DispatchLane pins the disposition of each provider audited in Section 2.
// The broader catalog still contains other special lanes (web/cookie sessions,
// placeholder URLs) that are outside this task, so the check is scoped to the
// five ids named by the audit rather than pretending the whole catalog is clean.
func TestM5DispatchLane(t *testing.T) {
	t.Run("cursor is offered through its wire executor", func(t *testing.T) {
		meta, ok := providers.ProviderRegistry["cursor"]
		if !ok {
			t.Fatal("cursor registry entry disappeared")
		}
		if meta.Hidden {
			t.Error("cursor must not stay hidden now that its wire protocol is implemented")
		}
	})

	for _, id := range []string{"vertex", "vertex-partner"} {
		t.Run(id+" removed", func(t *testing.T) {
			if _, ok := providers.ProviderRegistry[id]; ok {
				t.Errorf("%s still advertised in the registry", id)
			}
			if _, ok := providers.KnownProviders[id]; ok {
				t.Errorf("%s still has a wire configuration", id)
			}
		})
	}

	t.Run("huggingface stays image and stt only", func(t *testing.T) {
		meta, ok := providers.ProviderRegistry["huggingface"]
		if !ok {
			t.Fatal("huggingface registry entry disappeared")
		}
		if slices.Contains(meta.ServiceKinds, "llm") {
			t.Error("huggingface must not advertise a chat lane it does not dispatch")
		}
	})

	t.Run("gemini-cli uses the native lane", func(t *testing.T) {
		cfg, ok := providers.KnownProviders["gemini-cli"]
		if !ok {
			t.Fatal("gemini-cli wire configuration disappeared")
		}
		if cfg.Format != "gemini-native" {
			t.Errorf("gemini-cli Format = %q, want gemini-native", cfg.Format)
		}
	})
}

// TestFreepiDispatchLane pins the FreePI port: registry + wire config must
// exist and the FreePI lane must advertise its single-concurrency contract.
func TestFreepiDispatchLane(t *testing.T) {
	t.Run("freepi_present", func(t *testing.T) {
		meta, ok := providers.ProviderRegistry["freepi"]
		if !ok {
			t.Fatal("freepi registry entry disappeared")
		}
		if !slices.Contains(meta.ServiceKinds, "llm") {
			t.Error("freepi must advertise its llm lane")
		}
		cfg, ok := providers.KnownProviders["freepi"]
		if !ok {
			t.Fatal("freepi wire configuration disappeared")
		}
		if cfg.BaseURL != "https://api.freepi.ai/v1/chat/completions" {
			t.Errorf("freepi BaseURL = %q", cfg.BaseURL)
		}
	})
	t.Run("freepi_queue_limit_1", func(t *testing.T) {
		// The executor's queue is a capacity-one channel per token; pin the
		// contract by asserting the source declares the single slot and the
		// serialisation test exists. A future change that raises the limit
		// must update this guard deliberately.
		src, err := os.ReadFile("../proxy/executor/freepi_queue.go")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(src), "make(chan struct{}, 1)") {
			t.Error("freepi queue slot is no longer capacity 1")
		}
	})
}
