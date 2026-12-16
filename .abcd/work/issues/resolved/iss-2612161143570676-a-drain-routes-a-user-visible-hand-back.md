---
schema_version: 1
id: "iss-2612161143570676"
slug: "a-drain-routes-a-user-visible-hand-back"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Route a user-visible hand-back as the trust-rule one is routed: write one handed_back line on the open issue naming what needs deciding, mint no draft and no record, and let the person or the facilitator on auto promote, fix or reword it; update the route table, the judgement text and the drive's note intake to match."
resolution: "A drain routes a user-visible hand-back home and writes one handed_back: line on the open issue for a person, or the technical facilitator on auto, to decide; it no longer calls capture promote and mints no draft and no issue."
impact: fix
resolved_by:
  commit: "a724640d62"
---

A drain routes a user-visible hand-back by promoting the issue into a seed-only draft intent through capture promote (commands/drain.md, the hand-back route table; internal/core/implement/loop/drain.go), and a drive's kept note does the same when it is taken in. The person ruled (dcn-2612161143490004) that a hand-back writes no intent and no new issue: it returns the issue to the product thinker or the technical facilitator, who decides, the facilitator on auto. On 9 December a lane promoted five one-line documentation issues into near-empty drafts that sat unplanned for a week.
