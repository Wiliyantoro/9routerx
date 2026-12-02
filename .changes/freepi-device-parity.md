## Fixed
- FP-1: device consent is recorded ONCE in Start() immediately after the device-code request (2 attempts, ~300ms delay, 6s timeout, 4xx stops). Removed the per-poll consent POST that could 4xx into a non-pending error and surface a silent "error" state. Revised the two tests that pinned the old order.
- FP-2: the token poll body is now {session_id, timezone, locale} (machine timezone/locale), not the consent shape.
- FP-3: success decode accepts `token || access_token` so a live body carrying `token` is authorized instead of failing "no access_token".
- FP-4: the pending envelope carries `retry_after` via a typed FreepiPendingError so the handler's poll loop can honour the upstream backoff.
- FP-5: added `internal/proxy/executor/freepi_handshake.go` (launchSessionHandshake): GET /ads/next?slot=banner with the full client header set, fire the imp_url, report the impression, all bounded and fail-open, state keyed by hashed token with TTL housekeeping.
- FP-6: non-pending/non-success poll bodies are logged for live diagnosis.

## Verification
- Red-first: TestFreepiDeviceFlowConsentFailedStops failed before the fix (Start returned a device code despite a 403 consent), then passed.
- Revised: TestFreepiDeviceFlowConsentInStart (was ConsentBeforePoll) now pins Start=device->consent and Poll=token only.
- Handshake unit tests: banner+imp+impression counts, header set, grace-window suppression, fail-open, TTL eviction.
- Local gates: go build ./..., go vet ./..., go test ./... -count=1, bun test src, bun run build, bun run lint all PASS.
