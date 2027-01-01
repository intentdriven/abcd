---
schema_version: 1
id: "iss-2612312000456550"
slug: "agents-md-has-no-room-for-another"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "small checks after the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "AGENTS.md"
remedy: "Move detail from a section of AGENTS.md outside the managed block under the rules loader (.abcd/rules.json) until the file is at most 31,744 bytes, leaving 1 KiB free, with the AgentsMD tests of internal/core/lint still passing."
---

AGENTS.md is six bytes under the size limit its test holds it to, so it has no room for another sentence.

The file is 32,762 bytes and TestAgentsMDFitsTheSmallestReadersCap (internal/core/lint/conventionsfile_test.go) fails at 32,768. At most five more bytes can be added, and a change that adds a sentence to it fails the lint package, which is found only when the tests run. iss-2612061204507967 asks that the check before a merge measure the merged file; this record is about the room left in the file as it stands.
