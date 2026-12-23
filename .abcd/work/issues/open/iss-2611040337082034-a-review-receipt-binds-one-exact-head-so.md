---
schema_version: 1
id: "iss-2611040337082034"
slug: "a-review-receipt-binds-one-exact-head-so"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "the v0.17.0 cut and the overnight lanes, 2026-11-04"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land.go"
remedy: "Let a review receipt name the head it read and the earlier receipted head its delta starts from, so land accepts a chain; hold a preflight until the last review round where a lane expects changes; a test records a chain and refuses a gap in it."
---

A review receipt binds one exact head, so a one-line fix after a review means the whole review pair again, and a preflight already running is thrown away: on 2026-11-03 and 04 the CI split went through four rounds and its preflight was stopped three times. Reviewing a small delta costs little, but the receipt has no way to say that a delta was what was read.

2026-11-04: the same cost when only comments move. The change that followed #1401 took four review rounds, three of them for wording, and each read the whole branch again.

## Figures 2026-12-23

One session counted 31 review returns over four branches, the later ones confirming changes to tests and wording alone (measured).

## Figures 2026-12-23, second round

One session's count, from its logs: four queued full runs were stopped as superseded on 23 December, two on one branch and two on another (measured), and each of those branches went through several review pairs; a correction to one sentence in a record voids both reviews. It asks for a delta review to be accepted when only records changed. The help of abcd land now lists --rests-on, a delta review resting on a full one; whether that covers the remedy above, or was tried here, was not checked. The queue place lost by the same commit is iss-2612231247394103.
