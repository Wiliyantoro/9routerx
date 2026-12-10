---
bump: patch
---

fix(oauth): clarify the Muse Model API key mint refusal

An operator with a large free chat quota on muse.ai hit "403 Payment required"
when minting a Model API key and assumed it was a bug. The two are separate
products: the free chat plan's quota does not apply to Model API key mint.

The require_payment error now says so, and the Muse provider Notice repeats it
so the distinction is visible before the mint is attempted.
