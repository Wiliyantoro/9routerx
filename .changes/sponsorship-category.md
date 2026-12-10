---
bump: patch
---

feat(providers): Sponsorship category with SuperToken and three claimable slots

A new "Sponsorship" section renders just above OAuth. It holds SuperToken
(std.ai.id, a real OpenAI-compatible LLM lane at https://std.ai.id/v1) plus
three placeholder tiles ("Your Logo & Name Here (SPONSOR)") that cannot be
connected and point a reader at @yanstd888 to claim them.

- category.go: CategorySponsorship in CategoryOrder (before OAuth), label.
- provider_registry.go: ProviderMeta.Contact field; four Sponsorship entries.
- providers.go: SuperToken base URL.
- Guard test sponsorship_test.go: at most four slots, every placeholder has a
  Contact and a non-connectable authType, SuperToken serves llm. A mutation
  adding a fifth slot turns it red.
- Web: providers.ts category union + contact; ProvidersOverviewGrid renders the
  section (unfiltered by isChatProvider so placeholders show); AddConnectionModal
  disables save and shows the claim notice for placeholders; ProviderDetailView
  shows the contact handle.
- Counts: the three placeholder slots are UI-only (not in KnownProviders), so
  the provider total moves 395 -> 396 (SuperToken only), regenerated via
  providercount -write.
