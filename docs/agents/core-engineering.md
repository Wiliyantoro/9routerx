# Core Engineering Rules

Rules that govern every change to this repository. These are extracted from the
governing task files so an agent or contributor reads them before the first edit,
not after the first failed CI run.

## Default-OFF byte-identical

Every new runtime knob is default-OFF: with the env var (or setting) unset, the
program's behavior is byte-identical to before the change. The OFF branch must
be a direct pass-through to the old code path or a no-op guard, never a
"mostly equivalent" reimplementation.

- Read the knob with the repo prefix: `9ROUTERX_<AREA>_<KNOB>`. Unset / empty /
  unparseable means OFF.
- State the knob and its default in the doc comment of the gate function.
- Two test directions minimum: (a) knob ON does the new thing, (b) knob OFF is
  byte-identical to the historical path.
- A settings-DB knob (dashboard toggle) follows the same contract: absent key
  means OFF.

## TDD red-first

Write the test before the implementation and prove it is red (fails to build or
asserts the missing behavior), then green after. The red output goes in the PR
report as evidence the test actually pins something.

- A test that never failed proves nothing. If you cannot make it red, the test
  does not pin the behavior.

## Gates (per PR)

Run all of these before pushing. A green local run is the price of a PR.

- `go vet ./...` clean
- `go test ./... -count=1` green
- Web-touching changes: `bun run build` then re-run `go test ./...` SERIAL (the
  embedded `web/dist` races a parallel build)
- Svelte changes: `bun run ratchet:svelte` stays at or below the recorded baseline

## Changelog discipline

One fragment per PR at `.changes/<pr>-<slug>.md`. Never edit `CHANGELOG.md`
directly — `make changelog-merge` is the only thing that writes it, at release
time. See AGENTS.md section 7, step 6 ("Update Changelog").

- Do NOT create two fragments describing the same feature; a follow-up fix
  folds into the feature's canonical fragment, or the release note lists it twice.
