---
schema_version: 1
id: "iss-2612231500213252"
slug: "a-person-working-alone-in-a-main"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/occupancy/occupancy.go"
remedy: "Let `occupancy.sameHost` return `sessionname.SameHost(a.host(), b.host())`, which holds the boot-clock rule and the tolerance; `ReadSessionOnCounted` in the same file already uses it. Drop the exported `sessionname.SameBoot`, which then has no caller outside its package. Test, failing first: note session A from a table, then session B under the same process id from a table that puts the start one second later; A's marker is gone and `sharers` names no shared checkout. A second case has a first reading that took three seconds. Guard the other side: `sameHost` still tells starts ten seconds apart as two."
---

A person working alone in a main checkout on macOS can, after `/clear`, be counted as two sessions: the agent's file edits there are refused, and `abcd capture` and other record commands exit 3. `sameHost` (`occupancy.go`) compares two markers' start times exactly where neither holds boot-clock ticks, which is every pair on macOS. A start time is the moment of the read less an age that `ps` gives in whole seconds, so one process read twice can differ by a second. `Note` then keeps the old marker and `sharers` counts both. It needs a cut-off session-end hook (the host allows it 1.5 seconds) and a differing second: an estimated 5 to 13 pairs in 100, worked out from 25 `ps` readings. It can last until the host program closes. Not affected: Linux markers that both hold ticks, linked worktrees and the local tier. Read in the code; no live case was seen and no test was run. The register of session names had the same fault and was fixed in e6ec3a6da8 (15 October 2026), which allows for the length of the read; this comparison was not.
