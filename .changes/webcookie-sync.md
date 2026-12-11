---
bump: patch
---

fix(dashboard): stop offering Sync Models where no catalogue exists

- The provider catalog now carries two backend capabilities per provider:
  `modelsList` (writeConnectionModels can enumerate it) and `webLogin`
  (browserlogin.ConfigFor has a recipe). The dashboard reads them instead of
  its own hand-copied lists, which had drifted: web-cookie providers offered a
  Sync Models button that could only no-op, and several providers with a live
  catalogue showed no button.
- Sync Models is gated on `modelsList`; a sync that read nothing reports why
  (skipped provider with no listable catalog) instead of a "Sync complete."
  success toast.
- A 400 from a provider that HAS a catalogue path is now a failure
  (misconfigured connection: no base URL, no credential) instead of being
  folded into "not listable".
- Validation no longer reports "Valid" for web-session providers with no
  dedicated probe (muse-web, meta-web, musat-web, copilot-web, yuanbao-web,
  zai-web, notion-web, arena-ai): it reports the auto-check as unavailable
  rather than trusting a non-401/403 answer from a non-OpenAI endpoint.
- The browser-login buttons in Add Connection come from `webLogin`, so every
  provider with a generic recipe gets them.
