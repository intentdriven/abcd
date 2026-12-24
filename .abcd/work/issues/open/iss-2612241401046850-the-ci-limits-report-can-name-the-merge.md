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
remedy: "Count a ruleset only when it is active and covers the default branch, by the same reading internal/core/landing/ruleset.go uses, shared rather than copied. Test with a disabled ruleset and one on another branch: neither gives the figure."
---

The CI limits report can name the merge queue timeout of a branch that is not the default one. queueMinutes in internal/core/cilimits/report.go takes the largest check timeout of any merge queue in the ruleset mirror. It reads neither the branches a ruleset covers nor whether it is switched on, though its comment says it answers for the default branch. A queue on a release branch, or a disabled ruleset, can so give the figure. Read in the code on 24 December 2026.
