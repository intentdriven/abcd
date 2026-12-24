---
schema_version: 1
id: "iss-2612230003100633"
slug: "a-drain-that-stops-because-it-reached"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_move_summary.go"
remedy: "In drain_move_summary.go, treat an end at the cap like an end with nothing left: name the largest hand-back row's command, or abcd drain --dry-run when there is none. Keep abcd drain for a stop caused by origin, where it is the right next step. Add both cases to the ended-drain test."
---

A drain that stops because it reached the number of issues it was allowed ends by printing Run abcd drain. That starts a new drain with no limit, so an agent told to fix at most three issues, which steps the drain in text mode and follows that line, goes on past three. The page says the line should name the command for the largest group handed back. Agents that read the JSON form are not affected.
