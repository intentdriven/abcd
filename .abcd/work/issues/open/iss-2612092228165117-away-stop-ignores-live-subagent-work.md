---
schema_version: 1
id: "iss-2612092228165117"
slug: "away-stop-ignores-live-subagent-work"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "autonomous surge after the 2026-12-09 power cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/judge.go"
remedy: "Count a working tree that changed since the last wake, a live sub-agent or preflight the session started, or a load-gate wait naming the branch as movement; or let a scheduled wake release the stop when the session names the running work it waits on."
---

The away check's stop rule refuses a turn's end once the owed set has not moved over two wakes, even when the item at its head is being worked by a sub-agent the session dispatched (on 2026-12-09 an Opus implementer was editing drivecfg-1209's uncommitted tree while waiting at a saturated load gate): the rule reads only commits and pushes, so live work in the working tree, a running agent or a queued preflight counts as no movement, and the session is pushed into busywork or a stream of refused stops instead of waiting on its scheduled wake.

Seen again on 2026-12-10 between 00:40 and 02:10 GMT: the rule named drivecfg-1209 as unpushed and stalled for more than thirty turn ends while an Opus fix round held that branch mid-round (committed, rerunning its tests at a load gate above 90), and then while a reviewer pair read its head. Every other owed item had a running agent or preflight, so each refused turn end could only repeat a wait line.
