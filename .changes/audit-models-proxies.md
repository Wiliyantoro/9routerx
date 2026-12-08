## Fixed
- Proxy pool `random` strategy was ignored: `NextURL` always round-robined even
  when a pool was configured as `random`. It now picks uniformly at random for
  pools whose strategy is `random` (falls back to round-robin on the vanishingly
  rare rand error).
- Model lists were out of sync with upstream decolua/9router:
  - opencode + oc: missing `union-alpha` (Union Alpha Free) added.
  - cloudflare-ai + cf: 10 missing models added (`clef`, `clef-omni`, `clairic`
    as systemone, `deepseek-v4.1-flash-1017`, `gemma-4-26b-a4b-it`,
    `llama-4-scout-17b-16e-instruct`, `gpt-oss-120b`, `gpt-oss-20b`,
    `qwen3.8-27b`, `glm-5.3`).
- Dashboard catalog `web/src/lib/models.ts` synced so the parity test holds.
