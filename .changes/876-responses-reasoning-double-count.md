### Fixed
- Responses API usage no longer double-charges reasoning tokens: completion tokens exclude reasoning already nested in `output_tokens`, since pricing charges reasoning separately.

### Verification
- `TestParseResponsesUsageReasoningExcludesFromCompletion` and updated `TestParseResponsesUsageCachedAndReasoning` (completion 120 → 55); translator and pricing package tests pass.
