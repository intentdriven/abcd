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
remedy: "Move the walker into internal/fsutil returning (path, ok), with the guard's counting (a hop past 40 is not ok), and have guard and occupancy share it. Per dcn-2612131700218932, a walk that is not ok is refused everywhere: occupancy.CheckPath and CheckRecordPath return a refusal of their own naming the link cap, the file-tool hook maps it to a deny and never to its fail-open branch, and treeOf never reads it as a path in no checkout. Test each refusal with a chain of 41 links, watched fail first."
---

The guard's kernel walker (internal/core/guard/walkpath.go, kernelWalk) is a copy of occupancy.landing; the two already differ at the 40-link cap (guard refuses the walk, occupancy stops following links and joins the rest as names), so a fix to one will not reach the other.
