### Fixed
- The changelog-fragment job now exempts every conventional `chore` title, including Dependabot's `chore(deps):` bumps. Previously the `chore:*` glob missed `chore(deps):`, so every Dependabot PR failed the fragment check and could not be merged even after a title rename or a re-run with the old event payload.

### Verification
- Shell pattern check: `chore(deps): bump ...`, `chore: release ...`, and `[ImgBot] ...` match the exemption; `feat: ...` still requires a fragment.
- `actionlint` clean on `.github/workflows/ci.yml`.
