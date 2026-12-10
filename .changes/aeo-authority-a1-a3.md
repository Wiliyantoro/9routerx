---
bump: patch
---

docs(aeo): surface the benchmark, link the vs-* pages, record agent-test status

Fact density (practical weeks 2-4) and the orphan-page gap:

- wiki/comparison.md now quotes the measured benchmark instead of "on paper —
  no public benchmark": 5,920 RPS non-stream (11.7x), 5,437 stream (12.6x),
  42.5 MB RSS, with the method (hey, 5 ms mock upstream, SQLite WAL), the date,
  and the caveat that these are mock numbers, plus a link to RESULTS.md.
- wiki/index.md, wiki/faq.md (Q3/Q4/Q5, varied wording), README and
  wiki/comparison.md now link the vs-* pages, which were reachable only from
  the sidebar.
- wiki/client-setup.md gains a "Tested with coding agents" table that is
  honest about status: documented, not yet agent-tested (no live provider
  round-trip was run, so no "tested" claim is made).

Not done: an RTK compression run to back the 20-40% figure with a number (no
run was executed), and a named pull-quote (no owner-approved quote on hand).
