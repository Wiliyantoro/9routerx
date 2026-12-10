---
bump: patch
---

feat(aeo): TechArticle + FAQPage schema on wiki pages; drop noindex tg from sitemap

Practical.md asks for TechArticle on docs/compare pages. Every wiki page now
carries TechArticle JSON-LD (headline, canonical url, dates, named author), and
the FAQ page additionally carries a FAQPage built from its "## N. Question"
entries. The landing page's FAQPage (from README details/summary) is untouched
because it describes a different page.

tg.html and tg/index.html are Telegram-invite redirects that already carry
`meta robots noindex`; they were still listed in sitemap.xml. A sitemap is a
list of indexable URLs, so both are excluded now.
