---
bump: patch
---

docs(aeo): refresh the "checked live" star counts

wiki/comparison.md and the README matrix still said "checked live on Nov 14,
2026". The counts are re-read from the GitHub API at edit time and stamped
2026-12-10, matching the "read live on …" pattern the vs-* pages already use.
A stale "checked live" date is worse than none: it claims freshness the numbers
no longer have.
