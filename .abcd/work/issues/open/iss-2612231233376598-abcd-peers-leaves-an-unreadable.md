---
schema_version: 1
id: "iss-2612231233376598"
slug: "abcd-peers-leaves-an-unreadable"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/peers_summary.go"
remedy: "Count unreadable reservations as a second fact, shown only above zero, in the words abcd status uses, with abcd peers --list beneath, and only while the effective expiry is ahead of now. Say so in commands/peers.md. Test, failing first: beside TestPeersSummaryIsTheChosenLayout, one unreadable reservation within its hold and one past it give a count of 1."
---

abcd peers leaves an unreadable reservation that still holds a record out of its count, so it can tell a person or agent that 0 reservations are held while a record is taken. peersSummary counts live reservations only and gives no warning. abcd status counts an unreadable one separately, and abcd peers --list shows it with the time it holds until. The effect is small: it needs a malformed reservation, or one in a shape this abcd does not know, and abcd reserve, build and drain still refuse the record. Only work begun by hand without reserving would run beside the peer's. Rare: read in the code, no test run. Older than the reviewed commits.
