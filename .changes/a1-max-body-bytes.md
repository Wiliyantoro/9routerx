## Added
- Global, operator-configurable JSON request-body ceiling via
  `9ROUTERX_MAX_REQUEST_BODY_BYTES` (bytes). Raises the chat/embeddings limit;
  the media lanes keep their own larger 128MB ceiling regardless.
- Default (unset, empty, or non-numeric) keeps the 10MB default — an
  unconfigured gateway is byte-identical to before.

## Verification
- `TestResolveMaxBodyBytes` (unset/negative/positive), `TestMaxRequestBodyBytesFromEnv`
  (env unset/garbage/32MB), and the existing `TestMaxBodyByPathCeilings` /
  `TestBodyLimitRulesCoverMediaUploads` media ceilings all green.
- go vet + gofmt clean; `./internal/{middleware,app,db}` suites green.
- Docs: README + wiki/operations.md gained a `9ROUTERX_MAX_REQUEST_BODY_BYTES` row.
