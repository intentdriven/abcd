---
id: dcn-2612171717259766
slug: a-release-cut-times-each-phase-a-gate
date: 2026-12-17
on_auto: true
---
2026-12-17 — A release cut times each phase a gate refuses, but an ingest that refuses the composed changelog writes no timing line, and a practice run plans the timing log the real run appends. Grounds: the dry-run rule says a refusal of a verb's own input writes nothing and a real run writes only what its practice run planned; the preflight test caught both. Reverse by timing refused ingests and exempting the local-tier log from the dry-run rule.
