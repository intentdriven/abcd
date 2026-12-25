---
schema_version: 1
id: "iss-2612231601192461"
slug: "after-a-memory-warning-preflights-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_memory.go"
remedy: "Mark a narrow admission in the memory record. It holds the next waiter, narrow or whole, for `WaitNarrowSettle` (30 seconds); a whole run's admission holds for two minutes as now, and a record without the mark counts as whole. Some settle after every admission stays, as the seventh criterion of itd-2611012048006057 asks. A whole run pauses 15 to 60 seconds before it opens and a narrow one 1 to 5, so test that a queue of narrow runs cannot keep taking a whole run's turn. Make the load-figure sentence true or correct it. Test: a waiter opens 31 seconds after a narrow admission, not at 10; after a whole one it still waits. See it fail first."
---

After a memory warning, preflights and prechecks of every session of the account can wait minutes although memory is normal again: one small test run through `abcd implement load --wait --narrow` shuts both load gates to other waiters for two minutes. For ten minutes after pressure was last seen, `settling` in `load_memory.go` holds every other waiter for `WaitMemorySettle` after any admission, and the record does not say what kind of run was admitted. A narrow run's own hold is 30 seconds. Seen on 23 December in the gate's own lines: 15 of 16 such starts were narrow runs. The settle was often not the only cause of a wait. Nothing is lost, and a computer with no memory warning is not affected. The pages, the brief and the help say that a whole run counts a narrow one through the load figure alone; in those ten minutes that is not so. No test ran. Related: iss-2612132133274076.

Added 24 December 2026, from a comparison of all the open records with each other: The fourth LOAD rule in internal/core/rules/defaults/rules.json and commands/implement.md also say one run per two minutes. Change both: two minutes after a whole run, 30 seconds after a narrow one. iss-2612230853211192 shortens the same rule, so whichever comes second starts from the other's words. Test: the rule names both waits.
