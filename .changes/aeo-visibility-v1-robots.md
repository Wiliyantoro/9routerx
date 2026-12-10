---
bump: patch
---

feat(aeo): explicit per-bot robots.txt for AI crawlers

robots.txt only carried a wildcard `User-agent: * / Allow: /`. The site wants
AI crawlers to index it (AEO), but a wildcard rule folds every crawler into one
undifferentiated bucket: a search crawler that feeds citations and a training
crawler have different consequences and deserve a deliberate per-agent
decision, which is what practical.md asks for.

robotsTxt() now emits an explicit `Allow: /` block for each documented crawler
(GPTBot, OAI-SearchBot, ChatGPT-User, ClaudeBot, Claude-SearchBot, Claude-User,
PerplexityBot, Perplexity-User, Google-Extended, CCBot, Applebot-Extended,
Bytespider), then the wildcard and the sitemap. Nothing is disallowed. The test
asserts each bot's allow block, the wildcard, the sitemap, and the absence of
any `Disallow: /`. wiki/security.md gains a short "AI crawler policy" section.
