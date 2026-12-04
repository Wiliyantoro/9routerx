# Platform Hazards

Environment-specific traps on this Windows / Git-Bash checkout. These have each
caused a real incident; read before your first local build.

## CRLF / gofmt hazard

This checkout uses `core.autocrlf=true`, so tracked files read as CRLF on disk.
`gofmt -l` therefore flags many files wholesale and `git diff --check` reports
trailing whitespace on every line.

- **Never run `gofmt -w` on a CRLF file** — it rewrites every line and produces a
  whole-file diff that buries your real change.
- For a new file, format it correctly as you write it; `gofmt -l` should list only
  pre-existing CRLF files, never yours.
- Verify "trailing whitespace" findings are the CR artifact, not real: pipe the
  lines through `cat -A` — a clean line ends `$`, a CRLF line ends `^M$`, a real
  trailing space ends ` $`.

## web/dist embed race

`web/embed.go` is `//go:embed all:dist`. A parallel (or absent) `web/dist` breaks
the Go build and a stale one breaks the two SPA tests.

- After any web change: `bun run build` (from `web/`) FIRST, then
  `go test ./...` — serially, never in parallel with the build.
- A fresh clone / worktree has no `web/dist` at all: build before `go build ./...`.

## Git on this checkout

- `git reset --hard` on a branch that already holds committed work destroys that
  work (this bit the A7 branch once). Branch after committing, or push first.
- If a commit lands on local `main`, `git push origin <new-branch>` fails with
  "src refspec does not match any". Create the branch at that SHA, then reset
  `main` back to `origin/main`.
- `git worktree` and `git archive` apply `autocrlf` too — golden LF testdata
  becomes CRLF. Normalize in place or use `-c core.autocrlf=false`.

## JSON seam

The hot paths do NOT use stdlib `encoding/json`. There is an internal seam
`internal/fastjson` (alias `json`) over `encoding/json/v2` with
`Deterministic(true)` set globally, because upstream prompt-prefix caches key on
exact request bytes. Use the seam for request/response translation and
`encoding/json/jsontext` when you must preserve raw byte ranges. A prompt cache
distinguishes absent-field from explicit-empty — a plain Unmarshal collapses them.
