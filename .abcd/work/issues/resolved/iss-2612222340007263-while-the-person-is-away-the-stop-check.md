---
schema_version: 1
id: "iss-2612222340007263"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/sentinel.go"
remedy: "When the alarm is raised, hold the stop once for that session with the alarm as its only instruction (check what is left of the home folder, then stop), whichever row the judge chose, and on the next stop let it go with the alarm as the person's line, recorded as a stop of its own kind so abcd mode back shows it. Do not append the owed-work order to an alarm. Change the sentinel tests that pin the alarm followed by the owed work, and the sentence in commands/mode.md, with it."
resolution: "While the away record holds, the stop is judged on the raised alarm alone: one held stop a session with the alarm as its whole reason, then the stop let go and recorded, with no owed work read or marked"
impact: fix
---

While the person is away, the stop check's alarm that its home-folder sentinel has gone tells the agent to do two opposite things. FoldSentinelAlarm (autonomy/sentinel.go) puts the alarm, which says to stop starting programs and leave this for the person, in front of the held stop's own reason, which says work is owed and names the next item to push or take. The stop stays held for up to eight continuations, each with the same pair of orders, and a stop with nothing owed is told to reserve the next ready item under the alarm. The state is rare, since the sentinel has to go while the away record survives, but it is the one case the alarm was built for.

Added 24 December 2026, from a comparison of all the open records with each other: `FoldSentinelAlarm` runs after the session's state is saved and the stop is recorded (`hook_stop.go`). A hold made there keeps the wake that row 3 counted, the fault of iss-2612230851374779, and can leave a stop on record that did not happen. Judge the alarm before both. Use that record's helper, or write it here for all three holds. Test: row 3 followed by the alarm leaves the wake count unchanged and records no stop.
