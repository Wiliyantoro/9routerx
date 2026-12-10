---
bump: patch
---

feat(providers): explicit thinking format per custom model

A custom model's thinking levels were a coincidence of its name matching a
registry substring: `applyCustomCaps` merges modality flags and token limits but
cannot carry `ThinkingFormat` (it is not a bool), so a generic id fell back to
`levelBase` and a name like "gpt-5" picked up whatever the table guessed.

Custom models now carry an explicit `thinkingFormat` field ("" auto, "openai"
reasoning_effort, "none" no levels):

- db: `CustomModel.ThinkingFormat`, read in UnmarshalJSON (a legacy non-boolean
  caps value still decodes without dropping the row's limits).
- providers: `SetCustomModelThinkingFormat` stores the choice and invalidates
  the caps cache; the custom arm of `GetCapabilitiesForModel` applies it after
  `applyCustomCaps` ("none" also clears Reasoning).
- dashboard: the single save and the bulk save validate the value (400
  INVALID_THINKING_FORMAT otherwise); `publishCustomModelCaps` republishes it.
- web: an Add Custom Model "Thinking" dropdown; existing i18n keys reused.
