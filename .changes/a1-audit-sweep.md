## Fixed
- A-1 (headroom byte-gain guard): the guard compared only the WHOLE body, so a tool-heavy request (90 KB of unchanged tool schemas plus a message list that halved) was discarded whenever the body shrank under 5%. It now commits when either the messages or the body shrank meaningfully (5% and at least 256 bytes for the message delta, so a few bytes off a tiny message is not treated as a saving), and still refuses any body that grew on the JSON round-trip.
- A-12 (token-saver chain order comment): the comment claimed headroom "never sees the prompt this process is about to add", which is false — headroom receives the style prompts injected above it and RTK-compressed tool output. The comment now states the real order and the deliberate double-compress path; the global prefix/suffix prompt is the one headroom does not see.

## Not fixed (premise refuted on verification)
- A-11 (capacity-adapter partial-map merge): the audit claimed `applyCapacityAdapters` replaces the whole map on a partial write. In this tree `updateSettings` already merges at the raw JSON level before `parseSettings` runs, and `parseSettings` starts from `DefaultSettings()`, so a partial write never drops other pools. No change made; recorded as a refuted finding.

## Verification
- A-1 red-first: `TestCompress_CommitsToolHeavyMessageSaving` and `TestCompress_RefusesGrowingBodyEvenWhenMessagesShrink`; the existing phantom-savings table (including the 100→90 byte case that must stay rejected) still passes.
- Local gates: `go build ./...`, `go vet ./...`, `go test ./internal/headroom/ ./internal/handlers/chat/ ./internal/db/ -count=1` all PASS.
