---
schema_version: 1
id: "iss-2612222350445870"
slug: "in-a-model-matrix-run-with-two-or-more"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "Give one() a settle function that runs once, and call it as soon as the harness has returned and the trial's cost is known, before the compliance check and the scoring; lanes.next calls the same function afterwards, which then does nothing. It has to run once only, because settle adds to the spent total each time. Keep the lane and the local slot held as now, and keep the failure call before the settle on the error paths. Test that a second metered lane starts while the first copy is still being scored."
---

In a model matrix run with two or more metered models, one copy keeps the others waiting while abcd scores it. A harness that reports its cost only at the end holds all that is left of the spending cap, and lanes.next gives the hold back only after the copy's compliance check and abcd's own run of its tests, which may take up to 30 minutes, although the cost is known as soon as the harness ends. Every other metered lane stands idle for that time; the local lane does not. If abcd is killed during the scoring, the copy is counted at the whole remainder of the cap.
