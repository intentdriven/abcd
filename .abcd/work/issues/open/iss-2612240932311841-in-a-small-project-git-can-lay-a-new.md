---
schema_version: 1
id: "iss-2612240932311841"
slug: "in-a-small-project-git-can-lay-a-new"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/record_tiers.go"
remedy: "Let `abcd ahoy install` put a `.gitkeep` into `issues/open`, `intents/drafts`, `intents/planned` and `specs/open`, full ones too, and report a missing one. Say in the merge brief that a new record stays in the folder its own side gave it. Do not turn git's folder renames off: that changes merges of the project's code too. Test, failing first: after an install one branch closes the only planned intent, another plans a second; git merges them and the second is still planned."
---

In a small project git can lay a new plan among the finished ones. A branch that closes the only planned intent empties `planned/` and `specs/open/`, and git keeps no empty folder. If a second intent is planned on the default branch meanwhile, git takes the folders as renamed. The merge stops with `CONFLICT (file location)`, the second intent in `shipped/`, its spec in `closed/`, with no marks in the files. `git add` keeps them there. abcd's brief for that merge lists only these paths, and `abcd lint` does not notice, so a release can announce work nobody built. An issue abcd is building goes back to a person instead. A misplaced issue in `resolved/` is skipped by the ledger, with the reason. A managed project met this (iss-2609181121522692); the check made then passes a pair moved together. Tried with plain git for issues; the rest read.
