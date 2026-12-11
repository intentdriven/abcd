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
remedy: "Before abcd build opens a lane, check whether every test file the step lists already exists on the default branch and, if so, refuse that step with the commits that added them and the landed line to add, instead of briefing an implementer; and have the change that delivers a step outside the loop add its landed line in the same diff (a record-lint finding for a spec step whose listed tests all exist on the default branch with no landed line)."
---

A spec step delivered by a pull request outside the build loop (a surge branch, a lane landed by hand, a hand-made branch) gets no landed line, so a later abcd build of the intent opens that step again as if unbuilt. Seen twice on 2026-12-11: spc-2610301925429250 steps 1, 2 and 4 (pull requests 1532, 1820, 1588) and spc-2610230609005313 steps 1 and 4 (pull request 1822); each time an implementer was dispatched onto a finished step and the run was abandoned. Only the loop's own landing writes the line, and nothing checks for a step whose work is already on the default branch.
