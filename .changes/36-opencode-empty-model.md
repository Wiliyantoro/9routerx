### Fixed
- The Connect an AI client card now sends a `model` field and offers a model input. OpenCode requires a model id, so the form refuses to submit an empty one instead of writing `"models": {"": {"name": ""}}` (issue #36).
- Added `clientconfig.ModelRequiredAdapter` and implemented it on the OpenCode adapter. The connect endpoint returns 422 with an actionable message when a model-requiring adapter gets no model.
- `opencodeApplyEdits` now returns an error for an empty model, so the CLI path cannot write an empty provider models entry either.

### Verification
- `TestOpenCodeRequiresModel` and `TestOpenCodePlanRejectsEmptyModel` pin the adapter guard and confirm no config file is created.
- `TestHandleConnectClientOpenCodeRequiresModel` pins the 422 response; `TestHandleConnectClientOpenCodeWithModelShowsEdits` pins the dry-run edits with the chosen model.
- Full `tools/p1_gate.sh`, svelte ratchet and oxlint green.
