---
bump: patch
---

feat(clientconfig): add the smelt, forge and codewhale adapters

Ported from xrouter's cli-tools routes so `connect --tools` and the
/api/cli-tools/<tool>-settings endpoints cover three more agents:

- smelt: ~/.smelt/config.json (JSON). Root keys baseUrl (/v1), apiKey, model
  and a _managedBy marker. Reset drops the keys and removes a file left empty.
- forge: ~/.forge/config.toml and codewhale: ~/.codewhale/config.toml (TOML).
  One [openai] table with api_key, base_url (/v1) and model. Reset removes the
  table only when it holds nothing but our keys, so a user's own [openai]
  settings survive.

Writes go through the existing guarded path (atomic replace, backup, dry-run).
