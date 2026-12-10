---
bump: patch
---

feat(web): expose all four capacity-adapter pools

The backend already carried four capacity-adapter pools (vision, audioInput,
pdf, videoInput in settings.go), but the dashboard editor rendered only two.
An operator could not configure the pdf or video pools the router honors.

- CapacityAdapterSection now renders one card per pool from a descriptor
  list (was two hand-copied cards), so the four stay in step.
- types.ts CapacityAdapterState carries pdf and videoInput, and
  parseCapacityAdapterSettings reads all four through one helper.
- CombosView and ModelPickerModal accept the pdf/videoInput picker targets
  through one capacityPoolKey mapping instead of per-pool branches.
