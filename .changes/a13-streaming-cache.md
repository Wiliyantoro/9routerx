## Added
- Streaming semantic cache hit (A13). A STREAM request can now be answered from
  an entry a prior identical stream stored: the hit is replayed one SSE event at
  a time (flushed per event, never one giant chunk that some client SDK parsers
  time out on) with `Content-Type: text/event-stream`, and it dispatches nothing
  upstream and does not double-count usage — the existing RecordHit/tokensSaved
  path accounts for it. Store format is the stream aggregator's own payload
  (pure SSE bytes including the terminal `data: [DONE]`), saved with no new DB
  column.
- The streaming lane uses the SAME BuildCacheKey (session+model+prompt) as the
  non-streaming cache, namespaced under a `stream:` prefix so a stream answer
  never serves a non-stream request (different Content-Type).
- Default OFF via `9ROUTERX_STREAMING_SEMANTIC_CACHE=1`; unset keeps the
  streaming lane rejecting cache lookups/stores outright (the historical
  behaviour, still pinned by `TestSemanticCache_StreamBypass`).
## Verification
- Red-first: `TestStreamingCache_*` failed to build before `SetStreamingEnabled`
  existed; `TestSemanticCache_StreamBypass` proves the OFF path is unchanged.
- Round-trip (store SSE -> lookup returns it, content type event-stream); lane
  separation (a non-stream twin does NOT hit a stream entry); empty body never
  stored; gate off rejects both store and lookup.
- `replaySSE` flushes once per event and a cancelled client context stops the
  replay early (no writes, no flushes).
- go vet clean; full `go test ./... -count=1` green.
