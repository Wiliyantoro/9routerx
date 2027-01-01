package handlerutil

import (
	"testing"
	"time"
)

// CCE-06: a worker panic is recovered by the deferred RecoverWorker instead of
// crashing the process.
func TestRecoverWorkerRecoversPanic(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer RecoverWorker("test-worker")
		panic("boom")
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker goroutine did not finish")
	}
	// RecoverWorker on a clean exit is a no-op.
	func() {
		defer RecoverWorker("clean-worker")
	}()
}
