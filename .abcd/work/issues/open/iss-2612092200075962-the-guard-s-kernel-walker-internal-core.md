---
schema_version: 1
id: "iss-2612092200075962"
slug: "the-guard-s-kernel-walker-internal-core"
severity: "minor"
category: "tech-debt"
source: "review-followup"
found_during: "stagewrite-1209 ruthless review note 2"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/walkpath.go"
remedy: "Move the walker into internal/fsutil returning (path, ok), have guard and occupancy.CheckPath share it, and decide on the record what CheckPath does with a walk past the cap."
---

The guard's kernel walker (internal/core/guard/walkpath.go, kernelWalk) is a copy of occupancy.landing; the two already differ at the 40-link cap (guard refuses the walk, occupancy stops following links and joins the rest as names), so a fix to one will not reach the other.
