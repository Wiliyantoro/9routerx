### Fixed

- DeepSeek credentials stored as a JSON string wrapping the usual object are now unwrapped recursively instead of being returned as literal object text.

### Verification

- `go test ./internal/browserlogin/ -run TestDeepSeekUserToken -count=1`
- `TestDeepSeekUserTokenReadsEveryStoredShape` (new JSON-encoded object and double-encoded string cases)
