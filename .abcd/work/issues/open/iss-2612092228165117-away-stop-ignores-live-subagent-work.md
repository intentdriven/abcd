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
remedy: "Count a sub-agent working an owed item only through the proof iss-2611110707295084 holds."
---

The away check's stop rule refuses a turn's end once the owed set has not moved over two wakes, even when the item at its head is being worked by a sub-agent the session dispatched (on 2026-12-09 an Opus implementer was editing drivecfg-1209's uncommitted tree while waiting at a saturated load gate): the rule reads only commits and pushes, so live work in the working tree, a running agent or a queued preflight counts as no movement, and the session is pushed into busywork or a stream of refused stops instead of waiting on its scheduled wake.

Seen again on 2026-12-10 between 00:40 and 02:10 GMT: the rule named drivecfg-1209 as unpushed and stalled for more than thirty turn ends while an Opus fix round held that branch mid-round (committed, rerunning its tests at a load gate above 90), and then while a reviewer pair read its head. Every other owed item had a running agent or preflight, so each refused turn end could only repeat a wait line.

Seen again on 2026-12-21 around 00:20 GMT (filed first as iss-2612210023590524, closed as a duplicate of this record). The rule named a branch as needing a preflight while a sub-agent was building its next fix round, so its head was about to move, and while queueact-1220 held the session's only preflight. The full-gate wait did not apply because the session kept to one preflight at a time while the machine allowance (load.preflights) was three, so the gate never read as full. Lowering the run's ceiling (abcd implement load limit load.preflights 1) does not help: the stop check reads only the person's own allowance by design (owedread.go), so only the person's load.preflights, or ABCD_LOAD_PREFLIGHTS, set to the one-at-a-time practice lines the check up with it. One part is delivered: the Next: line names an item with no live work standing for it first, and one already marked waiting only when every item is (owed.go Owed.Next; iss-2612170721490387 asks the same for an item whose preflight is running). One part is left: a sub-agent rebuilding the item is still not counted, and it can only be counted once something proves it (iss-2611110707295084). A host monitor is never counted as movement, since a wait on an idle process would then hold a session forever.

## Note, 26 December 2026

Reported once more. Two helpers were busy in the background and the session woke itself three times an hour, yet the check went on refusing to end its turn. On the default branch the hook does hand the host's background task list to the judge, as `StopInput.BackgroundTasks`, but no code there looks at it.
