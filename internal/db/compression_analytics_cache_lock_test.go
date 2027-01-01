// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/analyticsrange"
)

// TestCompressionSummaryCacheDoesNotHoldLockDuringBuild proves a slow build for
// one window does not block a request for another window.
func TestCompressionSummaryCacheDoesNotHoldLockDuringBuild(t *testing.T) {
	repo, cleanup := setupAnalyticsTestDB(t)
	defer cleanup()
	resetCompressionSummaries()
	t.Cleanup(resetCompressionSummaries)

	oldLoader := compressionSummaryLoader
	t.Cleanup(func() { compressionSummaryLoader = oldLoader })

	now := time.Now().UTC()
	winA := analyticsrange.Resolve("30d", now)
	winB := analyticsrange.Resolve("7d", now)
	started := make(chan struct{})
	release := make(chan struct{})
	compressionSummaryLoader = func(ctx context.Context, r *Repo, win analyticsrange.Window) (*CompressionAnalyticsSummary, error) {
		if win.Cutoff().Equal(winA.Cutoff()) {
			close(started)
			<-release
		}
		return oldLoader(ctx, r, win)
	}

	doneA := make(chan error, 1)
	go func() {
		_, err := repo.GetCompressionAnalyticsSummaryCached(context.Background(), winA)
		doneA <- err
	}()
	<-started

	doneB := make(chan error, 1)
	go func() {
		_, err := repo.GetCompressionAnalyticsSummaryCached(context.Background(), winB)
		doneB <- err
	}()

	var errB error
	timedOut := false
	select {
	case errB = <-doneB:
	case <-time.After(2 * time.Second):
		timedOut = true
	}
	close(release)
	errA := <-doneA
	if timedOut {
		t.Fatal("summary build for one window blocked another window: cache lock held across DB work")
	}
	if errA != nil {
		t.Fatalf("first cached read: %v", errA)
	}
	if errB != nil {
		t.Fatalf("second cached read: %v", errB)
	}
}
