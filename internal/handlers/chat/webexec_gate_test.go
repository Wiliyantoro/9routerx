// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/proxy/executor"
)

// TestNewChatHandlerRestoresWebExecutorsGate pins the restart path for the
// global Web Executors toggle: the seed in server.go is env-gated, so the
// stored webExecutorsEnabled is what a restart must apply.
func TestNewChatHandlerRestoresWebExecutorsGate(t *testing.T) {
	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	prev := executor.WebExecutorsEnabled()
	t.Cleanup(func() { executor.SetWebExecutorsEnabled(prev) })

	for _, stored := range []bool{true, false} {
		name := "disable"
		if stored {
			name = "enable"
		}
		t.Run(name, func(t *testing.T) {
			executor.SetWebExecutorsEnabled(!stored)
			database, cleanup := setupChatTestDB(t)
			t.Cleanup(cleanup)
			repo := db.NewRepo(database)
			if err := repo.UpdateSettingsRaw(map[string]any{"webExecutorsEnabled": stored}); err != nil {
				t.Fatalf("UpdateSettingsRaw: %v", err)
			}
			NewChatHandler(repo)
			if got := executor.WebExecutorsEnabled(); got != stored {
				t.Fatalf("restored gate = %v, want %v", got, stored)
			}
		})
	}
}

// TestNewChatHandlerLeavesWebExecutorsGateWhenUnstored pins that a settings
// blob without the key does not silently switch the gate off.
func TestNewChatHandlerLeavesWebExecutorsGateWhenUnstored(t *testing.T) {
	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	prev := executor.WebExecutorsEnabled()
	t.Cleanup(func() { executor.SetWebExecutorsEnabled(prev) })
	executor.SetWebExecutorsEnabled(true)

	database, cleanup := setupChatTestDB(t)
	t.Cleanup(cleanup)
	repo := db.NewRepo(database)
	if err := repo.UpdateSettingsRaw(map[string]any{"unrelated": "value"}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	NewChatHandler(repo)
	if !executor.WebExecutorsEnabled() {
		t.Fatal("an absent webExecutorsEnabled key must not reset the gate")
	}
}
