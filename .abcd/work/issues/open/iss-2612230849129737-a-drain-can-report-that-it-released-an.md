---
schema_version: 1
id: "iss-2612230849129737"
slug: "a-drain-can-report-that-it-released-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "Use releasedThisHoldFor and its note on the single-issue path too, both in the early return and in the record write. Test: a run whose record holds released, reservation, release failed; releaseHandedBack must push one release."
---

A drain can report that it released an issue's reservation while the reservation is still held on origin, so peers are kept off the issue until the lease lapses. releaseHandedBack (reservation.go), for a run with a single issue, returns the note of any earlier release in the run record. It does not stop at a later reservation, so a release made before the run took the issue again counts as this one, and no new release is pushed. releasedThisHoldFor already stops correctly and is used for runs with several issues. It needs a release, then the run taken up again, then a failed release at the hand-back, then origin reachable when the drain routes it. The first release must come from a stop or the fast-forward's let-go; an ordinary end of a drive logs drive_released and does not set this up. That order is unlikely. It was read in the code and not run.
