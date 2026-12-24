---
schema_version: 1
id: "iss-2612231247462526"
slug: "a-build-refused-at-the-reservation-cap"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "Have a build refused at the cap wait and start when a slot frees, as a drain does, and have the refusal show beside each held record how long it has been held."
---

A build refused because one person already holds ten reservations is not tried again, and the refusal does not say how long each has been held. On 23 December 2026 on the other account a build was refused at 08:32 and started at 09:07, after another landing (35 minutes, measured); a second build, with --auto-plan, was refused at about 12:00 and went on only after a session released one of its own reservations by hand, held for a run that was blocked anyway. Another session looked for a free reservation by hand at 09:57, 10:44 and 11:27 and found all ten held each time. The workaround is a timed retry by hand. The refusal groups the held records by the copy that holds each (iss-2610161457209287, resolved) and gives no age. A drain already waits at the cap (iss-2610161015371794, resolved); a build refuses and asks to be run again. How many reservations one record costs is iss-2610160925028248.

## Note, 24 December 2026, twelfth round

On 24 December an issue could not be reserved until a pull request waiting in the merge queue had merged, although the work behind that request had been finished since the morning: the ten places include branches that only wait there.
