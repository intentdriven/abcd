---
schema_version: 1
id: "iss-2611190234100152"
slug: "the-start-s-peers-check-for-a-record-s"
severity: "nitpick"
category: "bug"
source: "agent-observation"
found_during: "autonomous run of 15 Nov 2026, fixing iss-2611190011141331"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/check.go"
remedy: "Make reservationHolder name a live tip from this copy whose holder the reader does not own (claim.Reservation.OwnHere) as a holder, leaving HeldBy's board text as it is, with a test that re-mints the holder id and finds the intent excluded at peers and its start refused alike."
---

The start's peers check for a record's own reservation (loop peerSnapshot.reservationHolder, through claim.Snapshot.HeldBy) passes every reservation from this copy, whatever its holder, while the reservation act backs off a live tip from this copy whose holder id the reader no longer owns. The outcome is already right: after a holder id is re-minted, build next and the board head exclude an intent this copy reserved under the old id at the check `overlap` (Contention's own-tip check, fixed under iss-2611190011141331), and a direct `abcd build <itd-N>` is refused at the reservation stage with exit 3. What is left is the label: the hold is on the intent itself, so the peers check, not overlap or the reservation stage, is where it should be named.

Added 23 December 2026: after abcd's home folder is lost, the person's own reservation is refused as `reserved by h_..., not by you; take other work`, by `abcd build` and by `abcd reserve --release`, while `abcd peers --list` marks it `this copy`. The way out, the old id in `holder-ids`, is printed only once, when the new id is made; tried, it works. When the reservation was made from this copy, let the refusal say so and repeat that way out.
