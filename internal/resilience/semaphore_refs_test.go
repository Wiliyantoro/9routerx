// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package resilience

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// A gate a caller just obtained from gateFor must not be dropped by a
// concurrent cleanup before that caller locks it.
func TestCleanupGateKeepsReferencedGate(t *testing.T) {
	ResetSemaphores()
	defer ResetSemaphores()

	g := gateFor("k", 1)
	cleanupGate("k", g)
	semMu.Lock()
	same := semGates["k"] == g
	semMu.Unlock()
	if !same {
		t.Fatal("gate was dropped while an acquirer still held a reference")
	}

	unrefGate(g)
	cleanupGate("k", g)
	semMu.Lock()
	_, exists := semGates["k"]
	semMu.Unlock()
	if exists {
		t.Fatal("idle unreferenced gate was not dropped")
	}
}

// Concurrent acquires and releases must never revive a second gate for the
// same key (which would double the cap), and every gate must be cleaned up.
func TestAcquireConcurrentRespectsCap(t *testing.T) {
	ResetSemaphores()
	defer ResetSemaphores()

	const limit = 2
	var running, peak atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := Acquire(context.Background(), "race", SemaphoreOptions{
				MaxConcurrency: limit,
				Timeout:        time.Second,
			})
			if err != nil {
				t.Errorf("Acquire: %v", err)
				return
			}
			n := running.Add(1)
			for {
				p := peak.Load()
				if n <= p || peak.CompareAndSwap(p, n) {
					break
				}
			}
			time.Sleep(2 * time.Millisecond)
			running.Add(-1)
			release()
		}()
	}
	wg.Wait()

	if got := int(peak.Load()); got > limit {
		t.Fatalf("peak concurrency = %d, want <= %d", got, limit)
	}
	semMu.Lock()
	left := len(semGates)
	semMu.Unlock()
	if left != 0 {
		t.Fatalf("leaked %d gates after all releases", left)
	}
}
