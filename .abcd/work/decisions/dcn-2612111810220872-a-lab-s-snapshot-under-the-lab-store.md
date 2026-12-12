---
id: dcn-2612111810220872
slug: a-lab-s-snapshot-under-the-lab-store
date: 2026-12-11
door: two-way
risk: low
reverse: "Drop the lab-store test from personsMainTree in internal/core/occupancy/occupancy.go and its test, citing a later decision."
files: ["internal/core/occupancy/occupancy.go"]
on_auto: true
---
2026-12-11 — A lab's snapshot under the lab store (~/.abcd.noindex/lab/) is not a person's checkout, so the rule that an agent session never writes records in a main checkout (dcn-2612111200395493) does not refuse a main working tree whose root lies under the lab store. Grounds: a snapshot is a standalone clone abcd mints for an agent to probe a pinned build in, its record writes are the probe's own and never reach the repository, and the worktree command the refusal names keys its store on the root commit the snapshot shares with the real repository, so the remedy would send the probe into the person's lane store (iss-2612111035265445).
