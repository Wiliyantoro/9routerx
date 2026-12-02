# Free-fallback chain tests no longer touch the live groq API

## Fixed
`TestFreeFallbackChain_*` seeded the provider under test with a local `httptest`
URL, but left the shared chat fixture's `conn-2` (provider `groq`) in place.
`conn-2` carries only an API key and **no** `baseUrl`, so
`getBestConnectionWithContext` could return it ahead of the seeded connection —
and with no `baseUrl` override it resolves to groq's catalog default, the real
`https://api.groq.com`. The first failed attempt was therefore a live outbound
call: green only when groq answered fast, red on an `http2: timeout awaiting
response headers` (it redded CI's race job after the v1.5.74 merge).

Each affected test now drops the catalog-seeded rows (`conn-1`, `conn-2`) before
seeding its own connections, via a small `dropCatalogSeededConns` helper — the
same `DELETE` the other chat tests already do. Every provider attempt in the
chain now runs against the test's own server.

## Verification
- Before: the first groq attempt logged `forward to https://api.groq.com/...`.
  After: every attempt logs `forward to http://127.0.0.1:...`.
- `go vet`, `gofmt`, and all `TestFreeFallbackChain*` tests pass; the full
  `internal/handlers/chat` suite passes (103s).
