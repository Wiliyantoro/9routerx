---
bump: patch
---

fix(aeo): repair broken free-tiers links and widen the dead-link checker

wiki/compliance.md linked [Free Tiers](/9routerx/free-tiers) three times, but
no such page exists (live 404); the free-tier quota information lives on
free-models.html and in docs/reference/FREE_TIERS.md. The links now point at
free-models.html, and that page gains a short "Free tier quotas & reset
windows" section with a few of the larger published limits copied from
FREE_TIERS.md.

The pages.yml dead-link checker only scanned relative `href="<slug>.html"`,
so root-absolute `/9routerx/<slug>` links slipped through CI — which is how the
404 shipped. It now resolves those too, and the two remaining absolute links in
compliance.md were made relative for consistency.
