### Fixed

- File uploads are bounded by `http.MaxBytesReader`, so bodies over 32 MB return 413 instead of spilling to disk without limit.

### Verification

- `go test ./internal/handlers/batches -count=1`
- `TestHandleCreateFileRejectsOverLimit`
