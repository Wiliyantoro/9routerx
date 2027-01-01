// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browserlogin

import (
	"errors"
	"testing"
)

// A stopped display must be restartable, and a failed start must not latch
// forever: both were broken by the sync.Once that never reset.
func TestAcquireVirtualDisplayRestartsAfterStopAndError(t *testing.T) {
	calls := 0
	fail := false
	oldStarter, oldCur := virtualDisplayStarter, virtualDisplayCur
	t.Cleanup(func() {
		virtualDisplayStarter, virtualDisplayCur = oldStarter, oldCur
	})
	virtualDisplayStarter = func() (*virtualDisplay, error) {
		calls++
		if fail {
			return nil, errors.New("xvfb start timeout")
		}
		return &virtualDisplay{display: ":99"}, nil
	}

	virtualDisplayMu.Lock()
	virtualDisplayCur = nil
	first, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || first.display != ":99" {
		t.Fatalf("first acquire = %v, %v", first, err)
	}

	stopVirtualDisplay()

	virtualDisplayMu.Lock()
	second, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || second.display != ":99" || calls != 2 {
		t.Fatalf("after stop: acquire = %v, %v, calls = %d; want a fresh start", second, err, calls)
	}

	stopVirtualDisplay()
	fail = true
	virtualDisplayMu.Lock()
	_, err = acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err == nil {
		t.Fatal("a failing starter must return its error")
	}
	fail = false
	virtualDisplayMu.Lock()
	third, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || third.display != ":99" || calls != 4 {
		t.Fatalf("after failure: acquire = %v, %v, calls = %d; want a retry", third, err, calls)
	}
	stopVirtualDisplay()
}

// If Xvfb exits while its handle is still cached, the next acquire must not
// reuse the dead display: it drops it and starts a fresh one.
func TestAcquireVirtualDisplayRestartsAfterExit(t *testing.T) {
	calls := 0
	oldStarter, oldCur := virtualDisplayStarter, virtualDisplayCur
	t.Cleanup(func() {
		virtualDisplayStarter, virtualDisplayCur = oldStarter, oldCur
	})
	virtualDisplayStarter = func() (*virtualDisplay, error) {
		calls++
		return &virtualDisplay{display: ":99", done: make(chan struct{})}, nil
	}

	virtualDisplayMu.Lock()
	virtualDisplayCur = nil
	first, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || first == nil {
		t.Fatalf("first acquire = %v, %v", first, err)
	}

	// Xvfb dies on its own; the cached handle is stale.
	close(first.done)

	virtualDisplayMu.Lock()
	second, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || second == first || second.display != ":99" || calls != 2 {
		t.Fatalf("after exit: acquire = %v, %v, calls = %d; want a fresh start", second, err, calls)
	}
	close(second.done)
	stopVirtualDisplay()
}

// A login's cleanup callback must not stop a replacement display that another
// login started after the first one exited.
func TestStopVirtualDisplayForKeepsReplacement(t *testing.T) {
	calls := 0
	oldStarter, oldCur := virtualDisplayStarter, virtualDisplayCur
	t.Cleanup(func() {
		virtualDisplayStarter, virtualDisplayCur = oldStarter, oldCur
	})
	virtualDisplayStarter = func() (*virtualDisplay, error) {
		calls++
		return &virtualDisplay{display: ":99", done: make(chan struct{})}, nil
	}

	virtualDisplayMu.Lock()
	virtualDisplayCur = nil
	first, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	stopFirst := stopFuncForDisplay(first)

	// The first display exits and a second login starts a replacement.
	close(first.done)
	virtualDisplayMu.Lock()
	second, err := acquireVirtualDisplayLocked()
	virtualDisplayMu.Unlock()
	if err != nil || second == first {
		t.Fatalf("second acquire = %v, %v; want a replacement", second, err)
	}

	stopFirst()

	virtualDisplayMu.Lock()
	current := virtualDisplayCur
	virtualDisplayMu.Unlock()
	if current != second || !second.running() {
		t.Fatal("stale cleanup stopped the replacement display")
	}
	close(second.done)
	stopFuncForDisplay(second)()
	virtualDisplayMu.Lock()
	current = virtualDisplayCur
	virtualDisplayMu.Unlock()
	if current != nil {
		t.Fatal("cleanup for the current display did not clear it")
	}
}
