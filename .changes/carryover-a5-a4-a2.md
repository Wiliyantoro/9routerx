## Changed
- A-5: `TestOVHModelPacingAndOptionalAuth` slept through two real 30s
  `ovhModelInterval` waits (60s wall clock) to assert same-model pacing. The
  pacer now reads an injectable clock (`ovhNow`) and sleep (`ovhWait`), and the
  test drives a fake clock that asserts the same-model call waits exactly one
  interval while a different model stays immediate. The `internal/proxy/executor`
  package dropped from 82s to 19s; the assertion is now exact (previously it
  only checked elapsed >= interval).

## Verified (no code change)
- A-4 arena: `arena-ai` is registered and wired (`executor/init.go:299`, with
  `lmarena`/`arena` resolving to it) and exported surface is intact. One gap to
  flag, not silently gloss over: the executor itself has no unit test — the only
  arena tests cover the dashboard playground (`arena_test.go`). Closing as wired;
  executor-level coverage remains available follow-up.
- A-2 trae: the executor authenticates with a static JWT (`Cloud-IDE-JWT`, see
  `traeHeaders`); there is no refresh-token path in the tree at all, so the
  "drop the stored refresh_token" premise is inapplicable on this version.
  Nothing to remove.

## Verification
- Mutation-checked: reverting the pacing formula makes the new test fail.
- `go vet` clean; full `internal/proxy/executor` suite passes in ~19s.
