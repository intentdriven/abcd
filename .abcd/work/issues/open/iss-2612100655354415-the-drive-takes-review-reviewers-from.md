---
schema_version: 1
id: "iss-2612100655354415"
slug: "the-drive-takes-review-reviewers-from"
severity: "minor"
category: "inconsistency"
source: "review-followup"
found_during: "second review of drivecfg-1209 at 8af7e01, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reviewset.go"
remedy: "Decide which layers own review.reviewers in a recorded decision, citing dcn-2612100550191154; if the repository layer keeps it, say so in commands/drain.md and the drive's drift line; if not, read it from the machine layer alone like the class map, with a test that a repository value is ignored."
---

The drive takes review.reviewers from the repository layer of .abcd/config.json as well as the machine layer, while the class map and effort are read from the machine layer alone, so a landed change to the repository file changes how many reviewers and of which class later runs start, with no stop; a second review of the drive-config branch raised it as unconfirmed, outside that branch's diff. It may be intended, since the 10 December rulings move reviewer policy into the repository, but no record says which layers own the reviewer set.

Checked again on 11 Dec: dcn-2612100711599321 now records which layers own review.reviewers (the repository layer keeps it; the class map and effort stay the machine's), so the first half of the remedy is done. The drive's drift line already reports a change to the reviewer set. What stays open is saying so in commands/drain.md and the test of the floor that decision schedules.
