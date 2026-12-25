---
schema_version: 1
id: "iss-2612232307396945"
slug: "the-two-reviews-of-a-plan-round-run-one"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Hand out both plan review briefs at once, each with a return slot of its own that only the return carrying that brief's digest fills, so that neither reviewer can hand in the other's return, which is what dcn-2610310456579563 keeps one review out at a time for; this refines that decision and needs one of its own; a test hands one lens's return in for the other and sees it refused."
---

The two reviews of a plan round run one after the other, and each round is stepped by hand: save a copy of the design review, receipt it, step the run, write and dispatch the record reviewer, then receipt and step again. On 23 December 2026 it was reported that each design review took 14 to 16 minutes and each record review 5 to 11, about 25 minutes a round, and that one plan and the plan split off it had five rounds that day. The record review runs whatever the design review says, so that one round finds everything. The order is deliberate: dcn-2610310456579563 keeps one review out at a time, so that neither reviewer can hand in the other's return, and it counts the price as the wall time of one review. Any project that plans with abcd's review stage has the same.
