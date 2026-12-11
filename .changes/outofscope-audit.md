## Fixed
- The provider catalog handler no longer writes the per-response claude-web
  `optInDisabled` flag into the shared cached catalog returned by
  `providers.GetCatalogByCategory`. The flag is applied to a copy of the
  registry entry, so concurrent requests cannot race and one response cannot
  corrupt what the next one reads.
- Capacity-adapter history trimming now returns the request untouched when the
  whole conversation fits the adapter model's window, and when trimming is
  needed it drops the OLDEST turns instead of keeping only the first six.
  Responses `input[]` items are handled: a `function_call` is recognised as a
  model turn boundary even without a role, and tool payloads (`arguments`,
  `output`) count against the budget.
- `/v1/models/{kind}` now resolves the same kinds as the bare kind listing:
  `systemone` and `rerank` no longer 404 through the versioned lookup, and
  `video` is exposed on `/v1/models/video` (advertising `/v1/videos/generations`)
  for providers that declare a video endpoint.

## Verification
- Red-first: `TestProviderCatalogDoesNotMutateSharedRegistry` failed before the
  copy (shared `OptInDisabled` flipped from false to true);
  `TestStripHistoryForContextLeavesFittingBodyAlone`,
  `TestStripHistoryForContextKeepsNewestMessages` and
  `TestStripHistoryForContextResponsesInputItems` failed before the trim fix;
  `TestHandleModelLookupVersionedKinds` and `TestKindEndpointVideo` failed
  before the kind-surface fix.
- Full Go test suites for the touched packages green; `go vet` clean.
