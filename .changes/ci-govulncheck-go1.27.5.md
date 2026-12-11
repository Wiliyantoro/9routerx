---
bump: patch
---

fix(ci): scan with Go 1.27.5 and refresh x/net

The Lint job's govulncheck step was red on main and on every PR. Two
causes, both fixed here:

- Six standard-library advisories were fixed in Go 1.27.5 (net/http,
  net/http/internal/http2, mime/multipart, encoding/json/v2). go.mod now
  pins `toolchain go1.27.5`, and setup-go is pinned to 1.27.5 in every
  workflow so CI cannot fall back to an older patch.
- One called advisory lived in golang.org/x/net v0.61.0 (GO-2026-7052,
  fixed in v0.64.0). Bumped, with the x/sync, x/sys, x/term and x/text
  patch bumps it requires.

Verification: govulncheck built with 1.27.5 reports "Your code is affected
by 0 vulnerabilities"; go build ./... and the tlsstealth, providers and
executor suites pass.
