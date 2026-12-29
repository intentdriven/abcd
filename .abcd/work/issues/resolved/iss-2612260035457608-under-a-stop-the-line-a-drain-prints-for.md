---
schema_version: 1
id: "iss-2612260035457608"
slug: "under-a-stop-the-line-a-drain-prints-for"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "disktests2-1225"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/stop.go"
remedy: "Give the reason under words that name the leaving, so that it cannot attach to the driver."
resolution: "The line now says that the drain left the run unhalted because of what follows. Where a read failed, that error's text remains the tail of the line. TestADrainsStopSaysWhyItLeftARunLast pins the new wording and failed against the previous one."
impact: fix
---

When a stop was on and a drain did not halt a run whose state file states another version, its message named that run's own driver as the one to act on the stop and then tacked on a clause opening with since. The clause was the drain's ground for not halting the run, yet from that position a person could take it for the driver's ground for acting.
