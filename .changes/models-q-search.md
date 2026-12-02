## Added
- `GET /v1/models?q=<term>` filters the model list to ids containing the term,
  case-insensitive (F11). The search runs after the per-key access filter, so it
  only ever narrows what the caller can already see; an absent or empty `?q=`
  returns the whole catalog, so existing clients are unaffected.

## Verification
- `TestHandleModelsQFilter` (substring narrows; no-match term returns empty — red
  first, `?q=` was ignored and returned all 3164), `..._CaseInsensitive`
  (`Claude` and `claude` agree), `..._AbsentListsEverything` (no `?q=` unchanged).
- `go vet`, `gofmt`, full `internal/handlers/chat` suite pass.
