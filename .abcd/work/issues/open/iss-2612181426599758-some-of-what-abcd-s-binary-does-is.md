---
schema_version: 1
id: "iss-2612181426599758"
slug: "some-of-what-abcd-s-binary-does-is"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "trial rewrite of five command pages, 2026-12-18 (iss-2612181406377027)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Derive abcd explain from the same sources the behaviour comes from, so the binary cannot change without explain changing: each flag, refusal code, JSON output field, guard rule and record-gate list is declared once in the registry the code reads, explain renders from that registry, and a drift test fails when the binary gains or loses an entry with no explain text. Then move the binary-only content the trial found into those entries before the full page rewrite cuts it, and make that move the first step of the rewrite brief."
---

Some of what abcd's binary does is described nowhere an agent can read on demand: it lives only in the binary's own output, registries or code, not in abcd explain. The 2026-12-18 trial rewrite of five command pages (iss-2612181406377027) found such content on status (the STATUS block's fields), guard (the lab-matrix and source allow-list rules) and capture (the record gates' field lists); a page in the shape prn-a-page-carries-procedure asks for cannot point at it, so it either stays on the page or is lost. Nothing ties explain to the binary either, so a flag, refusal, output field or guard rule added or removed later drifts from what explain says.
