---
schema_version: 1
id: "iss-2612250406442929"
slug: "the-reflect-verb-that-writes-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "build of iss-2612232149566399 step 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/reflect.go"
remedy: "Pass all three writers through the record writers guard with rows of their own in the table of the folders each verb writes."
---

The reflect verb that writes a retrospective under .abcd/development/retrospectives and the launch receipts verb that writes under .abcd/work/reviews do not pass the record writers guard. Where git ignores .abcd/ they write in a linked worktree a record no commit can carry back, and they keep neither rule of a main checkout.

Setup is a third such writer. Accepting the drain rule during it puts an accepted decision record in .abcd/development/decisions/adrs/ (internal/core/ahoy/drain_rule.go), by the same unguarded route.
