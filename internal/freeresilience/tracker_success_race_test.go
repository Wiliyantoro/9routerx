// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package freeresilience

import (
	"net/http"
	"testing"
)

// A success recorded while a failure is being classified must not be
// overwritten by the stale limit event.
func TestSuccessDuringClassificationWinsOverLimitEvent(t *testing.T) {
	store := &fakeStore{}
	entered := make(chan struct{})
	release := make(chan struct{})
	first := true
	tracker := NewTracker(FallbackConfig{Enabled: true}, store, func(provider, model string) string {
		if first {
			first = false
			close(entered)
			<-release
		}
		return RegimeUnknown
	})

	done := make(chan struct{})
	go func() {
		tracker.RecordOutcome("provider", "model", http.StatusTooManyRequests, []byte("rate limit"), 10, nil)
		close(done)
	}()
	<-entered
	tracker.RecordOutcome("provider", "model", http.StatusOK, nil, 10, nil)
	close(release)
	<-done

	if len(tracker.cooling) != 0 || len(tracker.openEnd) != 0 {
		t.Fatalf("stale limit event re-parked provider: cooling=%v openEnd=%v", tracker.cooling, tracker.openEnd)
	}
	if len(store.events) != 0 {
		t.Fatalf("stale limit event persisted: %v", store.events)
	}
}
