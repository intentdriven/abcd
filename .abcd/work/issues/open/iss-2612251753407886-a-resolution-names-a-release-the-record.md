---
schema_version: 1
id: "iss-2612251753407886"
slug: "a-resolution-names-a-release-the-record"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-third round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/shipped.go"
remedy: "Have record-lint report a resolved issue whose resolution says its repair was released in a version and which has no `shipped_in:` naming it. Test, failing first: such a record is a finding, and the same record with the field is not."
---

A resolved issue can say which release carries its repair and lack the field that the release cut reads.

The cut leaves an issue out of the next changelog when its `shipped_in:` names the release (`internal/core/changelog/shipped.go`), and record-lint does not hold that field against the words of the resolution, so a reviewer compares the two by hand. In this repository's ledger on 25 December 2026, 111 resolutions name a release and 1 of those records has no `shipped_in:` (measured). By reading the code, such a record can be announced a second time when it was resolved after the last tag. Any project that resolves issues after releasing their repair has the same.
