---
bump: patch
---

fix(providers): align nous, dahl, tokenharbor and gptme with their reference registries

- gptme: the executor could answer gpt-6-luna/gpt-6-1-terra while the catalog
  knew nothing about them. Both are now in ProviderModels (window 1050000 from
  xrouter's registry), the xrouter aliases (gm, gpt-me, gptme-web, gpt6-me)
  resolve, the request carries Origin/Referer, and the subscription-locked
  model answers 403 model_locked instead of a generic 400.
- nous: registered ForwardOpenAI like every other OpenAI-compatible peer (it
  fell through to the generic branch), and the capability table now covers
  every seeded model.
- dahl and tokenharbor: priority 120 and passthroughModels, as 9router's
  registry declares.
- opencode: AuthType "none", like its keyless peers.
