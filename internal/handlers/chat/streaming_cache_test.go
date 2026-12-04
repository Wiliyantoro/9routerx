// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

// countingFlusher counts flushes and delegates writing to an
// httptest.ResponseRecorder, so the test can assert the replay flushed per
// event while still capturing the bytes written.
type countingFlusher struct {
	rec     *httptest.ResponseRecorder
	flushes int
}

func (f *countingFlusher) Flush() { f.flushes++ }

// TestReplaySSE_FlushesPerEvent proves the aggregated SSE payload is rewritten
// event by event (each flushed before the next), never as one giant chunk — the
// framing some client SDK parsers require.
func TestReplaySSE_FlushesPerEvent(t *testing.T) {
	body := []byte("data: {\"a\":1}\n\ndata: {\"b\":2}\n\ndata: [DONE]\n\n")
	fl := &countingFlusher{rec: httptest.NewRecorder()}
	replaySSE(context.Background(), fl.rec, fl, body)

	got := fl.rec.Body.String()
	for _, ev := range []string{"data: {\"a\":1}", "data: {\"b\":2}", "data: [DONE]"} {
		if !strings.Contains(got, ev) {
			t.Errorf("replayed body missing %q:\n%s", ev, got)
		}
	}
	// One flush per non-empty event, not one for the whole payload.
	if fl.flushes != 3 {
		t.Errorf("flushes = %d, want 3 (one per event)", fl.flushes)
	}
}

// TestReplaySSE_AbortStopsReplay proves a cancelled client context stops the
// replay early — the writer does not keep emitting events the client is no
// longer reading.
func TestReplaySSE_AbortStopsReplay(t *testing.T) {
	body := []byte("data: one\n\ndata: two\n\ndata: three\n\n")
	fl := &countingFlusher{rec: httptest.NewRecorder()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // aborted before the replay starts
	replaySSE(ctx, fl.rec, fl, body)

	if fl.rec.Body.Len() != 0 {
		t.Errorf("aborted replay wrote %q, want nothing", fl.rec.Body.String())
	}
	if fl.flushes != 0 {
		t.Errorf("aborted replay flushed %d times, want 0", fl.flushes)
	}
}
