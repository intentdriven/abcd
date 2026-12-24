---
schema_version: 1
id: "iss-2612231534270240"
slug: "no-command-asks-whether-a-new-record-has"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "Before land pushes, list the records that are new in the range and name those that no reviewer has judged fit to be public."
---

No command asks whether a new record has been judged fit to be public. On 23 December 2026 asking it by hand, one record at a time for about 250 new records, took about two hours of one session (measured by the clock). Any project that keeps its records in a public repository has to ask the same before a push.
