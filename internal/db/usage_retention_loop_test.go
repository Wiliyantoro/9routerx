// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"testing"
	"time"
)

// A settings read failure must skip the pass, not fall back to the default
// retention and delete rows the operator asked to keep.
func TestRunRetentionPassSkipsWhenSettingsUnreadable(t *testing.T) {
	repo := retentionTestRepo(t)
	seedDetail(t, repo, "old", time.Now().Add(-48*time.Hour))
	if _, err := repo.RawDB().Exec(`DROP TABLE settings`); err != nil {
		t.Fatalf("drop settings: %v", err)
	}

	runRetentionPass(context.Background(), repo, time.Hour)

	if got := countRows(t, repo, "requestDetails"); got != 1 {
		t.Fatalf("requestDetails rows = %d, want 1 (pass must be skipped)", got)
	}
}
