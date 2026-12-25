---
schema_version: 1
id: "iss-2612232223300590"
slug: "with-facilitator-mode-on-auto-a-decision"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Count the decisions that are held and not yet reviewed. Show the count in `abcd --view facilitator` with the command that lists them, mark them in `abcd decide --list`, and let `abcd` with the decision's id say that it is held and name the review command. Test, failing first: with one held and one ordinary decision the view counts one, and none after the review mark."
---

With `facilitator.mode` on auto, a decision recorded as one-way is held: the record says `held_for: facilitator`, and the agent is told not to act on it, because the facilitator answers it in their own session (`internal/surface/cli/decide_gap.go`, line 63). Nothing tells the facilitator. In a test repository with one held decision merged, `abcd`, `abcd --view facilitator` in both forms, `abcd decide`, `abcd decide --list`, `abcd mode` and `abcd lint` did not mention it, and `abcd` with the decision's id said only `Recorded`. Only `abcd decide --list --json` carries the field. The README says that the facilitator's view counts each thing waiting on someone. The work behind the decision can wait until somebody opens the file or the agent mentions it. Nothing is done that was not allowed. First in v0.18.2.
