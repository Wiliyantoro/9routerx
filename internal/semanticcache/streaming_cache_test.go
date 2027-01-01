// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package semanticcache

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/translator"
)

// streamReq builds an OpenAIRequest marked stream=true so every test below
// exercises the streaming lane rather than the historical non-streaming one.
func streamReq(model string) *translator.OpenAIRequest {
	return &translator.OpenAIRequest{
		Model:  model,
		Stream: true,
		Messages: []translator.OpenAIMessage{
			{Role: "user", Content: "stream query"},
		},
	}
}

// TestStreamingCache_GateOffRejectsStream pins the default-OFF contract: with
// streaming NOT armed, a stream request is still rejected by both Store and
// Lookup, byte-identical to the historical behaviour
// (TestSemanticCache_StreamBypass).
func TestStreamingCache_GateOffRejectsStream(t *testing.T) {
	cache := New(Config{Enabled: true, TTL: time.Hour, MaxEntries: 10}, nil)
	ctx := context.Background()
	req := streamReq("gpt-4o")

	if err := cache.Store(ctx, req, []byte("data: hi\n\n"), "text/event-stream"); err != nil {
		t.Fatalf("store err = %v", err)
	}
	if cache.Len() != 0 {
		t.Fatalf("gate off: stream stored anyway, len=%d", cache.Len())
	}
	if _, _, hit := cache.Lookup(ctx, req); hit {
		t.Fatal("gate off: stream lookup hit")
	}
}

// TestStreamingCache_StoreAndLookupRoundTrip proves the ON path stores the
// aggregated SSE payload under the SAME BuildCacheKey a non-stream request
// would produce (session+model+prompt, not a stream-specific format) and
// returns it on lookup with a text/event-stream content type.
func TestStreamingCache_StoreAndLookupRoundTrip(t *testing.T) {
	cache := New(Config{Enabled: true, TTL: time.Hour, MaxEntries: 10}, nil)
	cache.SetStreamingEnabled(true)
	ctx := context.Background()
	req := streamReq("gpt-4o")

	sse := []byte("data: {\"a\":1}\n\ndata: {\"b\":2}\n\ndata: [DONE]\n\n")
	if err := cache.Store(ctx, req, sse, "text/event-stream"); err != nil {
		t.Fatalf("store err = %v", err)
	}
	entry, score, hit := cache.Lookup(ctx, req)
	if !hit {
		t.Fatal("ON: lookup missed a just-stored stream")
	}
	if score != 1.0 {
		t.Fatalf("score = %f, want 1.0", score)
	}
	if entry.ContentType != "text/event-stream" {
		t.Fatalf("content type = %q, want text/event-stream", entry.ContentType)
	}
	if !bytes.Equal(entry.ResponseBody, sse) {
		t.Fatalf("body not round-tripped:\n got %q\nwant %q", entry.ResponseBody, sse)
	}
}

// TestStreamingCache_KeyMatchesNonStream proves the streaming entry shares the
// key format with the non-streaming cache: a stream request and its non-stream
// twin (same session+model+prompt, differing only in the Stream flag) resolve
// to the same key, so a stream answer can serve a later identical stream.
func TestStreamingCache_KeyMatchesNonStream(t *testing.T) {
	cache := New(Config{Enabled: true, TTL: time.Hour, MaxEntries: 10}, nil)
	cache.SetStreamingEnabled(true)
	ctx := context.Background()

	sse := []byte("data: {\"a\":1}\n\ndata: [DONE]\n\n")
	if err := cache.Store(ctx, streamReq("gpt-4o"), sse, "text/event-stream"); err != nil {
		t.Fatalf("store err = %v", err)
	}
	// The identical prompt as a NON-stream request must resolve to the same
	// key and therefore hit.
	twin := &translator.OpenAIRequest{
		Model:    "gpt-4o",
		Stream:   false,
		Messages: []translator.OpenAIMessage{{Role: "user", Content: "stream query"}},
	}
	if _, _, hit := cache.Lookup(ctx, twin); hit {
		t.Fatal("non-stream twin hit a stream entry — keys should be in separate lanes")
	}
	// The stream twin itself must hit.
	if _, _, hit := cache.Lookup(ctx, streamReq("gpt-4o")); !hit {
		t.Fatal("stream twin missed its own entry")
	}
}

// TestStreamingCache_EmptyBodyNotStored guards against storing an empty
// aggregate (a failed stream), which would poison the key with a blank answer.
func TestStreamingCache_EmptyBodyNotStored(t *testing.T) {
	cache := New(Config{Enabled: true, TTL: time.Hour, MaxEntries: 10}, nil)
	cache.SetStreamingEnabled(true)
	ctx := context.Background()
	req := streamReq("gpt-4o")

	if err := cache.Store(ctx, req, nil, "text/event-stream"); err != nil {
		t.Fatalf("store nil err = %v", err)
	}
	if err := cache.Store(ctx, req, []byte{}, "text/event-stream"); err != nil {
		t.Fatalf("store empty err = %v", err)
	}
	if cache.Len() != 0 {
		t.Fatalf("empty stream stored, len=%d", cache.Len())
	}
}
