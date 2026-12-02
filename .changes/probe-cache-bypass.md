## Fixed
- P-1: A model-test probe now bypasses both cache layers. A probe sends a byte-identical body every run, so with the semantic cache enabled the SECOND probe of the same model was served from cache in ~0-1ms and reported ok from the cached body; "Test all" then looked superhuman because every repeat was a hit. Two probes now reach the upstream twice, and the measured latency is real.
- P-2: A probe that was refused before any upstream call is now reported as a note ("not tested: ..."), not painted red. A probe pinned to a disabled account, or a provider with no active connections, produced an instant error with latencyMs ~0 that read as "model dead". The pin is not redirected on purpose, so the honest answer is that nothing was asked of the model.

## Verification
- Red-first: TestProbe_SkipsExactPromptCache failed before the cache-gate change (first probe reached upstream 0 times, second would have been a HIT); TestNonProbe_StillUsesExactPromptCache pins the feature is not regressed.
- Red-first: TestProbeModelForHealth_DisabledPinIsNotAttempted failed before the note classification (a not-attempted refusal had an empty note and a non-empty error); passed after.
- Full local gates: go vet ./..., go test ./... -count=1, bun test src (926 pass), bun run build, bun run lint (0/0).
