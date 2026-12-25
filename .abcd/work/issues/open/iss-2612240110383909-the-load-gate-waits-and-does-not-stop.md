---
schema_version: 1
id: "iss-2612240110383909"
slug: "the-load-gate-waits-and-does-not-stop"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Where the load or the process table cannot be read for some looks in a row, end the wait with a refusal that names what could not be read and why, instead of waiting for the timeout; a test hands the gate a reader that fails and sees it end. iss-2612240110361325 holds the protection itself."
---

The load gate waits, and does not stop, where it cannot read the machine. On 24 December 2026 a first test run under hand-made write protection hung at the gate, and `ps` could not start there (observed). In the code the gate reads the process table with `/bin/ps` and the load with `sysctl`; where it cannot read either, it goes on waiting until its timeout and prints a waiting line that names the failed read (`WaitOnUnreadable` in `internal/core/implement/load_wait.go`). No such line was reported, and why was not traced. It cost one run and about 15 minutes (estimate). It is the other half of iss-2612240110361325, and was met while working around iss-2612232316506102. Any project using the load gate under a restricted run has the same.
