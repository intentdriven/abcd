---
schema_version: 1
id: "iss-2612240110445392"
slug: "text-in-commits-that-were-never-pushed"
severity: "minor"
category: "future-work-seed"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Add a command that rewords or leaves out named text on a branch that was never pushed, corrects the commit ids in its records and has the push refuse the old commits; a test rewords one message and finds the record's id changed and the old commit refused."
---

Text in commits that were never pushed can only be changed by hand. On 23 and 24 December 2026 comments and commit messages of one branch had to be reworded in commits already made: two rebuilds, about 30 minutes with the checks (estimate), with two scripts that write new commits, change the commit ids that resolved records name and keep a list of old ids to test before a push. No abcd command rebuilds a branch. iss-2612230826159867 is about such a stamp going stale when a commit is made again. Any project whose records name commits has the same.
