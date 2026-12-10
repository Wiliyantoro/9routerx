---
bump: patch
---

feat(clientconfig): add the jcode adapter and dotenv support

jcode keeps a provider profile in ~/.jcode/config.toml and the credential in
a dotenv file, ~/.config/jcode/provider-xrouter.env (upstream
cli-tools/jcode-settings). The adapter writes both: [providers.xrouter] with
type/base_url (/v1)/auth/api_key_env/env_file/requires_api_key and an optional
default_model, and JCODE_9ROUTER_API_KEY in the env file. Reset removes the
profile, the credential, and any file left empty.

Supporting changes:
- New FormatDotenv in the patch layer: one flat KEY="value" line is set,
  appended or removed; every other line is copied verbatim. Quoting and CRLF
  are handled, and a delete that empties the file is written (then removed).
- TOML booleans: the linear parser reports no byte range for a boolean value,
  so scanTOML recovers it from the key. Without it a boolean could not be
  read back after a write, and a delete removed the wrong line.
- The jcode CLI-tools card now documents what the adapter actually writes
  (provider profile xrouter, JCODE_9ROUTER_API_KEY, provider-xrouter.env).
