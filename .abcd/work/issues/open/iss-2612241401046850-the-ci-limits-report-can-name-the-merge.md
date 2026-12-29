---
schema_version: 1
id: "iss-2612241401046850"
slug: "the-ci-limits-report-can-name-the-merge"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "building a matcher for ruleset ref patterns, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/cilimits/report.go"
remedy: "Count a ruleset only when it is active and covers the default branch, by one reading shared with internal/core/landing/ruleset.go rather than copied. That reading compares names as plain text today, so it must first handle wildcards (iss-2610150656282243). Test with a disabled ruleset, one on another branch, and one that covers the default branch by a wildcard: only the last gives the figure."
---

The CI limits report can name the merge queue timeout of a branch that is not the default one. queueMinutes in internal/core/cilimits/report.go takes the largest check timeout of any merge queue in the ruleset mirror. It reads neither the branches a ruleset covers nor whether it is switched on, though its comment says it answers for the default branch. A queue on a release branch, or a disabled ruleset, can so give the figure. Read in the code on 24 December 2026.
