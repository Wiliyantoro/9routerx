### Fixed

- `HandleVideoGet` in `internal/handlers/chat/multimodal.go` now validates the `{id}` path segment before concatenating it into the credential-bearing upstream video URL. ServeMux matches on the escaped path but `PathValue` returns the unescaped segment, so `x%3Ffoo=bar` arrived as `x?foo=bar` and `%2e%2e` as `..`, letting the caller rewrite the upstream path or query. Anything that is not a single safe segment (letters, digits, `-`, `_`, `.`; not empty, `.` or `..`) is rejected with 400.

### Verification

- `go test ./internal/handlers/chat/ -run 'TestHandleVideoGet' -count=1` (new regression test routes through a real `ServeMux` with a failing RoundTripper: `/v1/videos/x%3Ffoo=bar`, `/v1/videos/%2e%2e`, `/v1/videos/a%2Fb`, `/v1/videos/a%5Cb`, `/v1/videos/x%23y` all return 400 and never reach upstream; a plain id still passes validation)
- `go test ./internal/handlers/chat/ -count=1`
