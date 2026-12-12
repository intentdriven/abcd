---
schema_version: 1
id: "iss-2612092221409401"
slug: "parity-guard-chapter-not-routed"
severity: "minor"
category: "inconsistency"
source: "plan-review"
found_during: "Fable review of the itd-22 harness-portability plan (spec spc-2612090343258694) at ae63e9a, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/17-guard.md"
remedy: "Add 17-guard.md to the packages of steps 3, 5 and 7, each rewriting the blocking-states passage for its new state."
---

Steps 3, 5 and 7 of the harness-portability spec each add a state in which the guard's hook holds a call (undeclared ABCD_HOST, unset plugin root, no host), but no step routes the brief's guard chapter, which still says one state blocks (17-guard.md:803, :818), so the design record contradicts the binary from step 3 on.
