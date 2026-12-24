# perf(syncbundle): batch-load connections and webhooks once

`importConnections` called `GetProviderConnectionByID` per connection inside
a loop, and `importWebhooks` called `GetWebhookTarget` per target inside a
loop — O(N) SELECT queries that dominated import time for large bundles.

- `repo.GetProviderConnectionsByIDs()` batch-loads connections by ID in one
  query; `importConnections` now builds an in-memory map for O(1) lookups.
- `repo.GetWebhookTargetsByIDs()` batch-loads webhook targets by ID in one
  query; `importWebhooks` now builds an in-memory map for O(1) lookups.
- Both batch methods handle sealed (vault) columns identically to the
  existing single-ID getters, so credential decryption is unchanged.

Default behaviour is unchanged — only the import path gets faster.

## Verification
- `go build ./internal/... ./cmd/...`
- `go test ./internal/db/ ./internal/syncbundle/` — all pass
