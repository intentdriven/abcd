---
schema_version: 1
id: "iss-2612201339487476"
slug: "with-the-person-s-preflight-allowance"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "comparison of two branches on 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/livework.go"
remedy: "Count holders as the gate does: above one slot read the process arguments once a check and count each busy unit once, with a unit at its race gate dropped."
resolution: "waitOnFullGate now reads the processes' arguments once per check above one slot and counts the person's own runs as the load gate does: a run beneath a unit parked at its race gate holds no slot, the runs beneath one running unit count once, and every other counted run, a queued one included, counts. A counted run queued at its first gate also shuts the gate whatever the slots, as the gate itself does for a later starter, while another account's queued waiter excuses nothing. Arguments that cannot be read, and a process at, above or beneath a counted run that the read left out without an error, are a note, and no branch is marked as waiting on the gate. A receipt read that fails is a note and leaves its branch unmarked. The mark says the gate is full while runs run, and shut while a run is queued where only that holds a later starter out."
impact: internal
---

With the person's preflight allowance above one slot, the away stop check counted a whole-run preflight parked at its race gate as holding a slot, and counted several markers beneath one unit of work as several slots, although the load gate itself counts neither. It could therefore call the gate full while a slot was free and excuse a stalled session that could have started its preflight.
