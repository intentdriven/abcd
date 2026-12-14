---
schema_version: 1
id: "iss-2612131808509808"
slug: "while-a-drive-waits-on-a-change-to-what"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "drivehook-1213 review of iss-2612131638030281"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "name in the wait line each reservation the drive holds and when it lapses, and say renewals are held back while the change stands; or end the wait, with the leaving lines, once a held lease would lapse before the next look"
---

While a drive waits on a change to what it holds that origin's tip does not account for (holdAtPass, internal/core/implement/loop/terminal.go), every renewal of a reservation it holds is a push the drive's own comparison refuses, so a lane's two-hour lease can lapse partway through a wait that may last until the drive's bound or eight hours, a failed renewal line is said each round, and a peer may reserve the issue; neither the wait line nor commands/drain.md says so. When the drive ended on such a change it named each reservation it left and when it lapses; the wait says neither.
