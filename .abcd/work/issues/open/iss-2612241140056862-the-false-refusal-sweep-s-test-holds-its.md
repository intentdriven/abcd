---
schema_version: 1
id: "iss-2612241140056862"
slug: "the-false-refusal-sweep-s-test-holds-its"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eleventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sweep_test.go"
remedy: "Keep the counted lines in a file beside the test, each named by its file and its text, in a fixed order, and have the test compare the lines instead of the number. Two branches that add a line each then merge as two lines, and a swap shows. Test, failing first: with as many lines as the file holds but one of them another, the test fails and names both."
---

The false-refusal sweep's test holds its ceilings as single numbers, which two branches can both change. `TestFalsePositiveSweepCeiling` compares a count of blocks and a count of warnings with two constants (`internal/core/guard/sweep_test.go`). A change that moves a count edits the constant, so a second branch has to measure again once the first has landed, and where only one side moved the number git merges it without a conflict. A count also cannot show a swap: one line leaving and another joining leave the number as it was. Seen on 24 December 2026, with one waiting branch raising a number while two others changed what it counts. Any project whose test holds a count of accepted findings has the same.
