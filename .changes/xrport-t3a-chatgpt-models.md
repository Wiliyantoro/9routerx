---
bump: patch
---

feat(providers): add the missing chatgpt-web models from xrouter

The 9RouterX chatgpt-web lane was already complete (executor, registration,
alias cweb), but its model list lagged xrouter's registry. Added the ids
xrouter publishes that were absent here: gpt-6, gpt-6-thinking, gpt-6-pro,
gpt-5-6, gpt-5-6-thinking, gpt-5-5-instant, gpt-5-5-thinking. Existing ids are
untouched.
