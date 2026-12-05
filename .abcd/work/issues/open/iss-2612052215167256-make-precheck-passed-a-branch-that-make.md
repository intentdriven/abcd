---
schema_version: 1
id: "iss-2612052215167256"
slug: "make-precheck-passed-a-branch-that-make"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Select precheck's named-package audits by what they are, not by a word list: run every test in the files that hold the surface's audit tests (facts_test.go and its kind), or have a test in the Makefile's own audit fail when a test named Test...AreThe... or reading the command tree is not matched by PRECHECK_AUDIT_TESTS; as a first step add Annotation, ClosedSet and ListSet to the pattern."
---

make precheck passed a branch that make preflight then failed on a surface audit test an hour later. Precheck picks the audit tests it runs in internal/surface/cli by a name pattern (PRECHECK_AUDIT_TESTS in the Makefile), and TestEnumFlagAnnotationsAreTheReadersSlices in facts_test.go matches none of its words. On 5 December a dashboard lane added two closed-set flags to decide without the matching closedSets entries: its precheck was clean, its preflight failed after a long queue, and the head had to move and be reviewed and preflighted again. Precheck exists to fail such an audit in minutes; a name list that a new audit test silently misses defeats it.
