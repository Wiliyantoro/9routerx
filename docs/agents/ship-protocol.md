# Ship Protocol

How changes leave this repository. Breaking these rules is how a release goes
wrong in a way that is expensive to undo.

## One PR per item

A logical change is one PR. Do not bundle unrelated items — a reviewer cannot
approve what they cannot scope, and a revert cannot cleanly undo a bundle.

## Merge discipline

- Merge only on green CI and owner approval.
- **No version bump between PRs.** The version moves exactly once, in the final
  PR of a release batch (bump-variant C). Every intermediate PR merges without
  touching the version.
- The release bump = GitHub release + GHCR + Docker Hub + npm together, one tag,
  manifest sha256, channel verification with real output (not assumptions).

## Forbidden

- `git push --force` / any history rewrite. Fix forward with a new commit.
- `git add -A`. Stage explicit paths only: `git add <file> [<file> ...]`.
- Editing canonical SVG assets (text-factual corrections + root width/height only).
- Removing or weakening a test to make CI green.
- Committing secrets. Tokens travel via env only, never printed, pasted, or hardcoded.

## Commit messages

English, conventional (`feat(scope):` / `fix(scope):` / `docs(scope):` /
`chore(scope):`), one logical change per commit, no emoji.
