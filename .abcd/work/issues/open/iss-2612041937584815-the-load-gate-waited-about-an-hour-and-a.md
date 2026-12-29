---
schema_version: 1
id: "iss-2612041937584815"
slug: "the-load-gate-waited-about-an-hour-and-a"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "landing queue, 4 December, about 19:40 GMT"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "When a wait at the load gate passes a set time (ten minutes, say), name in its waiting line the process groups that hold the most processes or CPU, with their leader's command and age, so a runaway outside the gate is seen at once. Name them only; never signal them, since the gate does not own them."
---

The load gate waited about an hour and a half without naming what held the load: a runaway command chain of about 3,500 processes, alive for over six hours, plus the crash reporter it set off, kept the load at 110 to 135. Every waiting run's line named only an ungated go test, so no session looked for the real cause until it read the process table by hand.

## Note, 24 December 2026, eleventh round

The same for memory. On 24 December five hook processes of abcd 0.19.0 in another account of the computer held 28 GB, and the gate closed for memory pressure; its line did not say who held the memory, and `ps` by hand found them. The fault of those processes is repaired in v0.19.2 (iss-2612230106465882). Asked for: when the gate waits or refuses for memory, name the processes that hold most of it, with their size, as far as the account may read them. And for load that no test makes: from 11:17 a full run stood 22 minutes without a test, with a load of 34 to 70 against a gate that opens below 32. `top` showed 37 to 44 per cent of the machine in the system itself, and a Time Machine backup was running beside another session's race stage. The gate was right to wait; its line could name such a cause (`tmutil status` says when a backup runs), so that somebody can decide whether to wait. Stopping a backup stays the person's act.

## Note, 25 December 2026, twenty-third round

Disk work does the same. A Time Machine backup and a scheduled trim, which reads each entry of the Go build cache, ran together and pushed the load to 120 and as high as 145 although memory pressure stayed normal. The load rule then let no queued run begin for ten minutes or more (partly measured). Asked for as well: the waiting line says when the load comes from disk work, and abcd's trim reads at low disk priority.
