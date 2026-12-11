---
bump: patch
---

fix(providers): gptme is keyless in every gate, not just in its label

The provider page advertised "No key required" while the connect form, the
validate endpoint and the chat dispatcher all demanded one. Every gate reads
the NoAuth flag, never AuthType:
- ProviderMeta gptme now sets NoAuth (the catalog and the UI read it).
- KnownProviders gptme now sets NoAuth (POST /api/providers/validate refuses an
  empty key without it, and connection selection refuses to dispatch).

The executor already ignores the key entirely, so nothing else changes.
