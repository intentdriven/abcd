---
schema_version: 1
id: "iss-2612240244578062"
slug: "a-record-s-state-copied-from-memory-into"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/abcd.md"
remedy: "Add a command that takes a text file and lists the state of every record it names; a test names an open, a resolved and a wontfix record in a file and reads the three states back."
---

A record's state copied from memory into two sessions' notes had been wrong since August. On 24 December 2026 two handover notes said that iss-2608221342506032 was open; it has been in `wontfix/` since August. Nobody had asked abcd. It was found before a build was planned on it, and cost about 5 minutes (estimate). `abcd <id>` says what one record is; no command takes a text and says that for every record it names. Any project where agents pass lists of record ids to each other has the same.

## Note, 24 December 2026, ninth round

A scheduled wake told a session to build a change that had been finished for an hour, because its text is fixed when it is made. A wake should name the handover and the standing rules, and no step of the work.
