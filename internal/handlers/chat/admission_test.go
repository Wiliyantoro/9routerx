// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/resilience"
)

// TestAdmissionDefaultsMatchDB keeps the two default pairs equal: db cannot
// import resilience (and vice versa), so the literals live in both packages.
func TestAdmissionDefaultsMatchDB(t *testing.T) {
	if db.DefaultProviderMaxConcurrency != resilience.DefaultMaxConcurrency {
		t.Fatalf("default concurrency drift: db=%d resilience=%d", db.DefaultProviderMaxConcurrency, resilience.DefaultMaxConcurrency)
	}
	if db.DefaultProviderMaxQueue != resilience.DefaultMaxQueueSize {
		t.Fatalf("default queue drift: db=%d resilience=%d", db.DefaultProviderMaxQueue, resilience.DefaultMaxQueueSize)
	}
	def := db.DefaultSettings()
	if def.ProviderMaxConcurrency != resilience.DefaultMaxConcurrency || def.ProviderMaxQueue != resilience.DefaultMaxQueueSize {
		t.Fatalf("DefaultSettings admission bounds = (%d, %d), want (%d, %d)",
			def.ProviderMaxConcurrency, def.ProviderMaxQueue, resilience.DefaultMaxConcurrency, resilience.DefaultMaxQueueSize)
	}
}

// TestAdmissionOptionsReadsSettings pins the mapping from the stored bounds to
// the gate options, including the nil-repo fallback used by handler tests.
func TestAdmissionOptionsReadsSettings(t *testing.T) {
	if got := AdmissionOptions(nil); got.MaxConcurrency != resilience.DefaultMaxConcurrency || got.MaxQueueSize != resilience.DefaultMaxQueueSize {
		t.Fatalf("nil repo options = %+v, want defaults", got)
	}
	repo := newTestRepo(t)
	if err := repo.UpdateSettingsRaw(map[string]any{"providerMaxConcurrency": 24, "providerMaxQueue": 96}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	got := AdmissionOptions(repo)
	if got.MaxConcurrency != 24 || got.MaxQueueSize != 96 {
		t.Fatalf("options = %+v, want MaxConcurrency 24 and MaxQueueSize 96", got)
	}
}

// TestNewChatHandlerAppliesAdmissionSettings pins the boot wiring: a stored
// bound is what the handler's controller enforces from the first request.
func TestNewChatHandlerAppliesAdmissionSettings(t *testing.T) {
	repo := newTestRepo(t)
	if err := repo.UpdateSettingsRaw(map[string]any{"providerMaxConcurrency": 7, "providerMaxQueue": 33}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	h := NewChatHandler(repo)
	opts := h.Resilience.SemaphoreOptions()
	if opts.MaxConcurrency != 7 || opts.MaxQueueSize != 33 {
		t.Fatalf("controller options = %+v, want MaxConcurrency 7 and MaxQueueSize 33", opts)
	}
}
