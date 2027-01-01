### Fixed

- `ListBatches` now pages with a keyset cursor on `(created_at, id)` matching its `ORDER BY created_at DESC, id DESC`. The old `id > ?` predicate ran against a different sort order, so page 2 repeated newer batches and skipped older ones. A paging regression test walks all pages and requires every batch exactly once.

### Verification

- `go test ./internal/db -run TestListBatches -count=1`
- `go test ./internal/db -count=1`
- `go vet ./internal/db`
