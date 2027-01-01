package proxy

import (
	"bufio"
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

type blockingIdleReader struct{ ch chan struct{} }

func (b *blockingIdleReader) Read(p []byte) (int, error) {
	<-b.ch
	return 0, io.EOF
}

func (b *blockingIdleReader) Close() error {
	select {
	case <-b.ch:
	default:
		close(b.ch)
	}
	return nil
}

// CCE-02: a normal scan must not mark the stream expired (the old watcher
// raced cancel() and could close the reader / flag expiry on a freshly read
// line).
func TestIdleWatchScanSuccessDoesNotMarkExpired(t *testing.T) {
	w := newIdleWatch(context.Background(), 500*time.Millisecond, nil)
	if w == nil {
		t.Fatal("newIdleWatch returned nil")
	}
	var sc *bufio.Scanner
	for i := 0; i < 50; i++ {
		sc = bufio.NewScanner(strings.NewReader("line1\nline2\nline3\n"))
		n := 0
		for w.scan(sc, strings.NewReader("")) {
			n++
		}
		if n != 3 {
			t.Fatalf("iteration %d: scanned %d lines, want 3", i, n)
		}
		if w.expired.Load() {
			t.Fatalf("iteration %d: expired set after successful scans", i)
		}
	}
	if err := scanErr(sc, w); err != nil {
		t.Fatalf("scanErr = %v, want nil after a clean scan", err)
	}
}

// CCE-02: a parent cancellation is reported as an error, not a clean EOF.
func TestIdleWatchParentCancelReportsError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	w := newIdleWatch(ctx, 500*time.Millisecond, nil)
	cancel()
	sc := bufio.NewScanner(strings.NewReader("a\n"))
	if w.scan(sc, strings.NewReader("")) {
		t.Fatal("scan() = true after the parent context was cancelled")
	}
	if w.expired.Load() {
		t.Fatal("expired set on parent cancellation")
	}
	if err := scanErr(sc, w); err == nil {
		t.Fatal("scanErr = nil after parent cancel, want context.Canceled")
	}
}

// CCE-02: an idle timeout still ends the scan cleanly (nil scanErr).
func TestIdleWatchIdleTimeoutEndsCleanly(t *testing.T) {
	w := newIdleWatch(context.Background(), 50*time.Millisecond, nil)
	br := &blockingIdleReader{ch: make(chan struct{})}
	sc := bufio.NewScanner(br)
	done := make(chan bool, 1)
	go func() { done <- w.scan(sc, br) }()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("scan() = true on an idle stream")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("scan did not return after the idle timeout")
	}
	if !w.expired.Load() {
		t.Fatal("expired not set after an idle timeout")
	}
	if err := scanErr(sc, w); err != nil {
		t.Fatalf("scanErr = %v, want nil for an idle timeout", err)
	}
}
