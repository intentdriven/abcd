---
schema_version: 1
id: "iss-2611221728043111"
slug: "abcd-build-of-an-issue-that-this"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/check.go"
remedy: "In ledgerNote give the level checkout the same instruction: when origin holds the record neither open nor finished and this checkout holds it open, say the record has not reached origin and to land it there first, whether or not the checkout is behind."
---

abcd build of an issue that this checkout holds open and origin holds neither open nor finished says to land the record on origin first only when the checkout is also behind origin; a checkout level with origin gets the disagreement with no instruction

Added 23 December 2026: the refusal's remedy sends the person to `abcd drain --dry-run`, which does not list such an issue either, so the two printed steps lead in a circle. The preview's half has a record of its own (iss-2612232223253714). A commit without a push changes neither answer; after a push both work. The repair for the level checkout asked for here stays right, and the remedy it prints should be to land the record on origin first.

Added 24 December 2026: landing the record on origin first does not suit a fix that carries its own record. A session filed an issue on a branch and built the fix on a branch stacked on it, so both land together. `abcd build` refused with exit 2, since origin did not hold the record, and with it went the reservation a build makes. The work went on with none, so another session could not see from the reservations that the issue was being fixed. The refusal could also name the by-hand way, `abcd reserve <id> --footprint <path>`, for a fix that lands with its record: a reservation made by hand works without the record on origin. It still backs off from a finished record, from another holder's reservation and from a footprint that overlaps one.
