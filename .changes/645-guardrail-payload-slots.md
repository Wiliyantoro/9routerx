### Fixed

- Guardrails outbound SSE: a frame carrying several judged slots (content plus tool-call arguments, or an Anthropic text plus partial_json) now masks every slot instead of writing the whole masked text into the first one, leaving the rest unredacted and panicking on the next slot; the slot cursor is bounds-guarded.

### Verification

- `go test ./internal/guardrails/ -count=1`
- `go test ./internal/guardrails/ -run 'TestEncodePayload|TestSetPayloadText' -count=1`
- `go vet ./internal/guardrails/`
- `GOEXPERIMENT= golangci-lint run --new-from-rev origin/main ./internal/guardrails/...`
