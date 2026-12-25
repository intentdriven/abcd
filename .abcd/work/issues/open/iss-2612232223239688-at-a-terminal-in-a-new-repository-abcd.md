---
schema_version: 1
id: "iss-2612232223239688"
slug: "at-a-terminal-in-a-new-repository-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Let the full run return an empty list that is not nil, so that only a run that stopped early is filled from the first look. It changes no check. Test, failing first: an install whose prompter says yes to everything ends clean, its `needs_you` holds no step for something that is in place, and its `next` does not send the person to such a step."
---

At a terminal in a new repository, `abcd ahoy install` answered with Proceed, yes to the commit checks and yes to the identity ends with `clean` and `abcd is set up in this repository`. It then lists about fourteen steps under `Needs you` that the same run has just done, among them the configuration file, the commit hook and the ignore rule for abcd's private folder. `Next` says to do step 1 and run the command again. The second run gives a short, true report, and nothing is damaged. The cause is in `internal/core/ahoy/apply.go`: a full run with nothing left over returns a list that is nil (line 457), which line 79 takes for a run that stopped early and fills from what was missing before the set-up. A run that leaves a step over, as `--yes` does in a new repository, lists what is really left. Present since v0.16.0.
