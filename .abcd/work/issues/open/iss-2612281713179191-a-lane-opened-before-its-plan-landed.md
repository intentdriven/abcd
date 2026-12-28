---
schema_version: 1
id: "iss-2612281713179191"
slug: "a-lane-opened-before-its-plan-landed"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a build run on 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "While a lane holds no commit of its own, have a brief stage that finds the plan missing at the lane's base read the default branch again, move the branch and the recorded base to its tip with the same hook checks the worktree stage makes, and judge there; and refuse a build before any lane is opened where the default branch does not hold the plan"
---

A build run whose lane was opened before the intent's plan was on the default branch can never go on. The worktree stage records the default branch's tip as the lane's base (internal/core/implement/loop/lane.go, lane.BaseSHA, its only assignment), and the brief stage reads the intent and the spec from that commit on every later step (brief.go, readBriefSources). When the plan is missing there it refuses and names landing the plan as the remedy; after the plan has landed it refuses in the same way, also when the empty lane branch has been moved forward to the new default branch, since the recorded base does not move. Seen on 28 December 2026 with run-2612281041002268 for itd-2612241131523235: lane base 0bc12bb839, where the intent was still a draft, and the plan on the default branch since 66951942b9. No verb carries such a run on: `implement step --discard` ends the lane but leaves its step unbuilt and an intent's run in progress (commands/implement.md), so the way out is to remove the run's directory by hand and build afresh. Related: iss-2610230059199116 (a brief rendered at the lane's base misses what the run recorded later).
