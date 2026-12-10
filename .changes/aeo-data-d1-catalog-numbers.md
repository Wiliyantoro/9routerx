---
bump: patch
---

fix(aeo): sync catalog numbers across llms.txt, site footer and npm description

`site/llms.txt` said 394 providers / 11 web cookie, the site footer said
"394 providers", and the npm package description (live on npmjs.com since
v1.1.3) still said 155 providers / 28 OAuth / 248 free models. The README and
counts.json already carried the correct 395 / 317 / 35 / 31 / 12.

All surfaces now quote the live count, and `TestDocsCountsMatchSource` (the
GA-1 gate) is extended to scan `site/llms.txt`, `tools/sitegen/template.go` and
`.github/workflows/npm-publish.yml` in addition to the README, so the drift
cannot return silently. The npm description only reaches the registry on the
next publish.
