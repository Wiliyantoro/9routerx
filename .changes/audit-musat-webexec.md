---
bump: patch
---

fix(dashboard): make the musat-web webexec toggle actually work

The /dashboard/webexec switch for musat-web was a no-op in three places:
- `applyWebExecSettings` never read `webExecMusatEnabled` back from the stored
  blob, so the status always reported off.
- The toggle handler did not drive the executor's runtime gate
  (`SetMusatWebEnabled`), so traffic stayed refused even with the flag on.
- The gate was not restored at startup, so a restart reset it to off.

Now the toggle writes the row, applies the gate live, and a fresh chat
handler restores it from settings.
