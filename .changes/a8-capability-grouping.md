## Added
- Capability auto-grouping for the combo model picker (A8). With the toggle on,
  the picker re-partitions the flat provider list into Vision / Reasoning /
  General groups so an operator picks a model by what it can do rather than by
  which provider it came from. A model lands in its strongest bucket (vision
  beats reasoning), so every model still appears exactly once — nothing is lost
  or duplicated by the regrouping.
- Default OFF via the dashboard `comboCapabilityGrouping` setting; unset keeps
  the picker grouping by provider exactly as before.
## Verification
- Red-first: `pickerData.capability.test.ts` failed to import
  `autoGroupByCapability` before it existed.
- Gate off returns the provider groups unchanged; gate on partitions into
  vision/reasoning/general with the strongest-bucket rule (a vision model does
  not also appear in general); an empty provider list yields no groups.
- Settings parse + repo round-trip for the toggle (missing key = false,
  wrong type = false).
- `tsc -b` clean; svelte-check ratchet at baseline (63 errors, 0 new unresolved
  identifiers — the two `ResolvedPickerExtras` duplicate errors are pre-existing
  on main); `bun run build` + embedded `go test ./...` green.
