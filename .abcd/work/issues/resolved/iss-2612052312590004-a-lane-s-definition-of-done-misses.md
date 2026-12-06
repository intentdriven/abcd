---
schema_version: 1
id: "iss-2612052312590004"
slug: "a-lane-s-definition-of-done-misses"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_bundle_one_test.go"
remedy: "Have the lane's gated run and precheck also run, for every package a change touches, the tests that compare against committed testdata (goldens and snapshots, found by their reads of testdata/), which are fast; and have a golden test's failure name its update switch so the regeneration is one command."
resolution: "make precheck (cmd/precheck-audits) now also runs the tests that read committed testdata in every package the change since the default branch touches, which a lane runs first; TestABundleOfOneIsTodaysDrain's failure names its golden and the one command that regenerates it"
impact: internal
---

A lane's definition of done misses golden and snapshot tests elsewhere in a package it changed, so a deliberate change of rendered text fails only at the full preflight, hours into the queue. On 5 December a dashboard lane added a paragraph to the drain's judgement request; its gated runs covered only the tests it changed, precheck runs no loop tests, and TestABundleOfOneIsTodaysDrain, whose frozen goldens frame that request, failed in preflight after a 50-minute loop run. The fix was regenerating two goldens with a test switch, a three-second run, and then another review pair and preflight. It is the second preflight of the evening lost to a cheap test the lane never ran (the precheck audit-name gap is the first).
