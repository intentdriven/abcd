---
schema_version: 1
id: "iss-2612301350551673"
slug: "texts-ask-for-a-commit-without-naming-a"
severity: "minor"
category: "inconsistency"
source: "impl-review"
found_during: "building the main-checkout rule, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/derive.go:264"
remedy: "Have each text that asks an agent for a commit, switch or restore name the worktree to do it in, or the abcd ahoy worktree add command that makes one, from one shared sentence where the code composes it; where a step is the person's own to take in a terminal, have the text say so."
---

Messages, next steps and command pages tell their reader to commit, switch or restore and name no worktree. Under the main-checkout rule of itd-148, an agent that follows one of them in a main checkout is refused what the text asked for.

Where, by line as the default branch has them at 14e8fdf555:
- internal/core/changelog/derive.go 264 to 269 and 362, and findings.go 349
- internal/core/launch/gates.go 1060 and internal/core/launch/scaffold/branch.go 50
- internal/core/ahoy/install_summary.go 85, 105, 110, 115, 195, 210 and 250
- internal/core/sweep/deleteproof.go 639
- internal/core/landing/land.go 336, 483, 501 and 507, mergecheck.go 82 and withdraw.go 379
- internal/core/landreview/landreview.go 185 and 197
- internal/core/ahoy/conventions.go 514, banlist_scaffold.go 761 and host_reach.go 132
- commands/ahoy.md 325

The release's own texts (the release protocol, the receipts commands and the launch command page) name the release's worktree since 859fd9029c.
