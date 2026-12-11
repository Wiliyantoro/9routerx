---
bump: patch
---

feat(dashboard): Proxy Harvest daemon toggle + the settings parse it needs

- Fixed the parse gap: `proxyHarvestEnabled/Target/LoopMinutes` were stored in
  the settings blob but never read back, so the harvester daemon was
  unreachable through the settings API. `applyProxyHarvestSettings` reads them
  with the same "absent or zero is not an instruction" guards as the other
  sections, and both numeric keys joined `numericSettingKeys`.
- New "Proxy Harvest Daemon" card in Profile settings: enable toggle, alive
  target and loop interval, wired into both settings load paths and the save
  payload.
- Boot clamp: a stored loop interval of 0 would make time.NewTicker panic;
  it now falls back to one hour.
- i18n for id and zh.
