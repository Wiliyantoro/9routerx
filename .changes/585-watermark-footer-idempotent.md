## Fixed
- Watermark footer injection is now idempotent: a chained gateway or a model echoing an earlier turn no longer appends another footer to streams, and repeated trailing copies in non-stream answers collapse to one (#560).

## Verification
- `go test ./internal/middleware -count=1` (duplicate-footer cases for chat, Claude and Responses streams, plus non-stream collapse)
- `go test ./... -count=1`
