// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package tunnel

import (
	"testing"
	"time"
)

// TestWatchURLChange_ExitsOnClosedChannel pins the LEAK-3 fix: the goroutine
// parked on `range urlCh` must return once urlCh is closed. Previously it
// never returned — one leaked goroutine per tunnel enable — because nothing
// closed urlCh after the pipe readers finished.
func TestWatchURLChange_ExitsOnClosedChannel(t *testing.T) {
	urlCh := make(chan string, 1)
	done := make(chan struct{})
	onURL := func(string) {}

	go func() {
		watchURLChange(urlCh, onURL)
		close(done)
	}()

	// Send one URL through, then close. The goroutine must exit.
	urlCh <- "https://abc123.trycloudflare.com"
	close(urlCh)

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("watchURLChange did not exit within 2s after urlCh close — goroutine leak")
	}
}
