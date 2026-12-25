---
schema_version: 1
id: "iss-2612240539253757"
slug: "reserving-a-record-again-to-add-files"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/prepare.go"
remedy: "Never shorten a live reservation of one's own unless `--lease` is given, and name both the old and the new end in the answer where they differ. A test reserves for 24 hours, reserves again with one more file and reads the same end. Build it with iss-2611101317363963, which asks the same for automatic renewals. Where they differ this one holds: a shorter term given with `--lease` on a hand reservation is taken, and every other renewal keeps the later end."
refines: [iss-2611101317363963]
---

Reserving a record again to add files shortens the reservation. On 24 December 2026 a reservation that would have run until 04:09 UTC on 25 December ended at 06:55 UTC on 24 December after one more `abcd reserve` that added three files; the answer said renewed and gave the new time. A reservation that names no `--lease` gets the default of two hours from now, also when it renews the caller's own live reservation (`internal/core/claim/prepare.go`), and the answer does not name the old end. Unnoticed, it would have run out in the middle of the work. Any project that uses reservations has the same.

## Note, 25 December 2026

`abcd reserve --renew <id>` with no `--lease` shortens in the same way, through `decideRenew` in internal/core/claim/remote.go. Test, failing first: a reservation with 20 hours left, renewed without a length, does not end earlier; `--lease 2h` typed still does what it says.
