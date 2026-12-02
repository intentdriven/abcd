---
schema_version: 1
id: "iss-2610151050383937"
slug: "two-brief-chapters-share-number-37"
severity: "minor"
category: "inconsistency"
source: "agent-observation"
found_during: "v0.15.0 run 2026-10-15"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/README.md"
remedy: "Renumber every surface chapter that shares a number (37: embargo, memory, reserve, session; 38: announce, land; 40: checklist, sweep; 41: agents, explain), the later to land taking the next free number, update each README row, the release-gate manifest's briefDocs and every link, and have the brief-register test refuse two chapters with one number."
---

Two brief surface chapters both carry the number 37: 04-surfaces/37-embargo.md and 04-surfaces/37-reserve.md, each minted on its own branch, and the chapter table in 04-surfaces/README.md lists two rows numbered 37. Nothing refused it, because each branch numbered its chapter after the highest on its own base.

Carried over from iss-2610252214479123 when it was closed as a duplicate: the collision has grown. 37-memory.md is a third 37, and 38-announce.md and 38-land.md share 38 (04-surfaces/README.md:47-51). At 6f268a0 the tree holds four 37s (embargo, memory, reserve, session), two 38s (announce, land), two 40s (checklist, sweep) and two 41s (agents, explain), so the renumbering takes every shared number in one change.
