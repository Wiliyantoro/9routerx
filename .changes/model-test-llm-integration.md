---
bump: patch
---

test(integration): pin the catalog "llm"/"chat" kind on the model test probe

The dashboard's Test / Check All sends ModelItem.kind, whose fallback is
"llm"; the probe used to refuse it with 400 "unsupported model kind: llm"
before any request. The new integration case drives the production router with
both names and asserts a real upstream chat call and an OK verdict.
