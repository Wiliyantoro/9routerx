// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/proxy/executor"
)

// TestNewChatHandlerRestoresMusatWebGate pins the restart path: the dashboard
// toggle stores webExecMusatEnabled, and a fresh handler must apply it to the
// runtime gate or every restart silently switches the lane back off.
func TestNewChatHandlerRestoresMusatWebGate(t *testing.T) {
	t.Setenv("MUSE_WEB_ENABLED", "")
	executor.SetMusatWebEnabled(false)
	t.Cleanup(func() { executor.SetMusatWebEnabled(false) })
	database, cleanup := setupChatTestDB(t)
	t.Cleanup(cleanup)
	repo := db.NewRepo(database)
	if err := repo.UpdateSettingsRaw(map[string]any{"webExecMusatEnabled": true}); err != nil {
		t.Fatalf("UpdateSettingsRaw: %v", err)
	}
	NewChatHandler(repo)
	if !executor.MusatWebEnabled() {
		t.Fatal("the stored musat-web switch was not restored on startup")
	}
}
