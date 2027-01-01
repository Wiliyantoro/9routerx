### Fixed

- NVIDIA TTS requests now have a deadline. The whole synthesis request (connection rotation and response body read) is bounded by `context.WithTimeout`, defaulting to 120 seconds and configurable with `NVIDIA_TTS_TIMEOUT` in seconds. Deadline expiry returns `504 Gateway Timeout` instead of hanging. Connection selection now passes that deadline to its database reads, and an upstream error body that outlives it also returns `504`.

### Verification

- `TestNvidiaTTSTimeoutEnv` — default, valid, zero, negative and invalid env values.
- `TestForwardNvidiaTTS_UpstreamSlowHitsDeadline` — a slow upstream is cancelled and the handler returns `504` within the deadline.
- `TestForwardNvidiaTTS_ErrorBodyDeadlineReturns504` — an upstream error body that stalls past the deadline returns `504`.
- `TestPoolDispatchTransport_DoesNotMarkMemberFailedAfterDeadline` and `TestRoundTripWithPoolFailoverDoesNotMarkCancelledRequest` — an expired request does not put proxy members into the failure cooldown.
- `ROUTERX_BLOCK_NET=1 go test -count=1 ./internal/handlers/media`
