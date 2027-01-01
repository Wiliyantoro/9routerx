### Fixed

- `internal/handlers/media/gemini_image.go`: the Gemini image lane no longer dereferences a nil connection when locking a model after an upstream failure, and no longer formats a nil cause as `%!w(<nil>)` when no connection is active.

### Verification

- `go test ./internal/handlers/media -count=1` (includes new `TestGeminiImageNoConnection`) and `go vet ./internal/handlers/media/` pass; `gofmt` clean.
