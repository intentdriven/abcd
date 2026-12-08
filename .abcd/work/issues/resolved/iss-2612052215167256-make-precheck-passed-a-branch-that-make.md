---
schema_version: 1
id: "iss-2612052215167256"
slug: "make-precheck-passed-a-branch-that-make"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Run in precheck, whole, every package a branch changes whose tests take seconds (internal/core/refusal takes under a second), and select precheck's named-package audits by what they are, not by a word list: run every test in the files that hold the surface's audit tests (facts_test.go and its kind), or have a test in the Makefile's own audit fail when a test named Test...AreThe... or reading the command tree is not matched by PRECHECK_AUDIT_TESTS; as a first step add Annotation, ClosedSet and ListSet to the pattern."
deferred_after: v0.18.1
deferral_reason: "The person ruled on 6 December that this fix starts first after the release publishes, together with the cut's other leftovers; the 5 December cut ships the narrower golden-test and conflict checks of selfopt-1206 meanwhile."
resolution: "make precheck now runs every test of each package the change touches whose tests take seconds (all but its own lists and PRECHECK_LONG_PACKAGES), and PRECHECK_AUDIT_TESTS matches every command-package test that reads the whole command tree or is named for a set against its source, which a new test in cmd/precheck-audits holds it to"
impact: internal
---

make precheck passed a branch that make preflight then failed on a surface audit test an hour later. Precheck picks the audit tests it runs in internal/surface/cli by a name pattern (PRECHECK_AUDIT_TESTS in the Makefile), and TestEnumFlagAnnotationsAreTheReadersSlices in facts_test.go matches none of its words. On 5 December a dashboard lane added two closed-set flags to decide without the matching closedSets entries: its precheck was clean, its preflight failed after a long queue, and the head had to move and be reviewed and preflighted again. Precheck exists to fail such an audit in minutes; a name list that a new audit test silently misses defeats it.

Recurrence, 6 December: the same gap failed a second lane in the same cut. marketplace-1205 added a refusal code whose next-command template held a placeholder the ledger does not accept. The ledger test that says so, TestNextIsACommandATemplateOrNone in internal/core/refusal, runs in under a second, but precheck neither names that package in PRECHECK_AUDIT_PACKAGES nor matches the test by a word in PRECHECK_AUDIT_TESTS. The lane failed its preflight after 140 minutes in the queue, and the head moved and was reviewed again. A second instance in one cut is escalated to major, under the principle watch-the-cut-for-what-abcd-could-catch.

## Deferral 2026-12-06

Deferred past v0.18.1: The person ruled on 6 December that this fix starts first after the release publishes, together with the cut's other leftovers; the 5 December cut ships the narrower golden-test and conflict checks of selfopt-1206 meanwhile.
