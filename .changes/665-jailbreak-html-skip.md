### Fixed

- `htmlToText` in `internal/handlers/dashboard/jailbreak_import.go` opened the skipped region with a prefix match on the raw tag text, so `<header>` matched `head`, while the close only matched the exact tag `</header>`. `skip` stayed above zero and every line after it was dropped from the imported prompt. The element name (tag text up to the first attribute) is now compared exactly on both sides.

### Verification

- `go test ./internal/handlers/dashboard -run TestJailbreakImportTextKeepsContentAfterHeader -count=1 -v` (new regression test; fails on origin/main with `text "" is missing "Nav"`)
- `go test ./internal/handlers/dashboard -count=1`
