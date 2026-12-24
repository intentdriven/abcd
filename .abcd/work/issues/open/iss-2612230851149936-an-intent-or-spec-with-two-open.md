---
schema_version: 1
id: "iss-2612230851149936"
slug: "an-intent-or-spec-with-two-open"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/spec/questions.go"
remedy: "Report a second live Open Questions heading as a layout statement from spec.LayoutStatements, with its own description and remedy: the readiness row, the build's start check and the lint rule all read that list, so one change covers them. Test: a record with an empty first section and a question in a second one is not ready."
---

An intent or spec with two Open Questions headings is read only up to the first section, so it can be called ready while the second still asks questions. openQuestionsIn in questions.go uses a reader that returns at the first matching heading of any depth, so a settled '### Open questions' earlier on a page also hides the real section, and nothing reports the duplicate. abcd intent ready can then report ready, and abcd build can start it. The open questions row gates both. The scope conditions check does fail on a duplicated heading, although in abcd intent ready it only advises and it binds at a build's start. This was found by reading; no test was run. No record in the store has two such headings today; it would take a hand edit or a merge that appended a section.
