## Changed

- Migrated the Go module path from `9routerx/proxy` to `github.com/yanstd888/9routerx`: the `go.mod` module directive, every internal import, and the linker symbols used by the Makefile, Dockerfile, `build.sh` and build docs. No packages were renamed or moved and no dependencies were added.
- Historical `CHANGELOG.md` entries keep the old path; `CHANGELOG.md` is not edited by PRs.

## Verification

- `rg -n --hidden --glob '!.git' --glob '!CHANGELOG.md' '9routerx/proxy' .` returns no matches (before: 1268 files / 2584 occurrences).
- `go mod tidy` exits 0. Its only proposed go.sum edit is dropping two pre-existing unused `github.com/go-chi/chi/v5 v5.4.0` hashes (the module requires v5.5.0); go.sum was restored so this PR carries no dependency-file change. `go.mod` differs only in the module line.
- `go vet ./...` exits 0.
- `go build -o <scratch>/9routerx.exe ./cmd/9routerx/` exits 0; `9routerx version` reports the real version (`1.13.0`).
- A build with `-X 'github.com/yanstd888/9routerx/internal/updater.CurrentVersion=9.9.9-modtest'` prints `9.9.9-modtest`, proving the new linker symbol resolves.
- `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./cmd/9routerx/` exits 0.
- `(cd web && bun run build)` exits 0 (Bun is this repo's lockfile tool); `gofmt -l` on the changed Go files is empty; `go test ./... -count=1` exits 0.
