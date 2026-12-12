---
schema_version: 1
id: "iss-2612111358234412"
slug: "a-spec-step-delivered-by-a-pull-request"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "build runs of itd-2610301750162657 and itd-2610091016262335"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/spec/steps.go"
remedy: "Before abcd build opens a lane, read the step's tests line for both shapes it is written in, test file paths and Test function names (many tests lines are prose naming functions), and refuse the step only when it names at least one test and every named Test function is on the default branch inside the packages its packages line names (a path alone counts only when the file did not exist at the spec's planning commit, so a step adding cases to an earlier step's file is not matched); name the landed line to add: the head of the pull request that carried them, found as the second parent of the first first-parent merge containing the commit that added them, or that commit itself where the pull request was squash- or rebase-merged. A renamed or deleted test never matches, so the step falls through to a lane as today. Add a record-lint finding for a spec step whose named tests all match that way with no landed line, so a change that delivers a step outside the loop adds its line in the same diff. A read on 2026-12-11 by that method found 28 such steps across six specs (records-1211l)."
---

A spec step delivered by a pull request outside the build loop (a surge branch, a lane landed by hand, a hand-made branch) gets no landed line, so a later abcd build of the intent opens that step again as if unbuilt. Seen twice on 2026-12-11: spc-2610301925429250 steps 1, 2 and 4 (pull requests 1532, 1820, 1588) and spc-2610230609005313 steps 1 and 4 (pull request 1822); each time an implementer was dispatched onto a finished step and the run was abandoned. Only the loop's own landing writes the line, and nothing checks for a step whose work is already on the default branch.
