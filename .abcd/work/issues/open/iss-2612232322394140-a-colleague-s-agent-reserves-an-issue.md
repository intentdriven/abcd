---
schema_version: 1
id: "iss-2612232322394140"
slug: "a-colleague-s-agent-reserves-an-issue"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/record_summary.go"
remedy: "Give the expired state its own words, such as `not reserved (a hold ran out <when>)`, for another person's hold and for your own other copy. Add `until <time>` to a live one, and the age of the view when it is over an hour. Test, failing today: a line in the expired state contains neither `reserved by` nor `reserved by your other copy`, and a live one shows its end."
---

A colleague's agent reserves an issue for two hours and never releases it. Days later `abcd <iss-N>` still says `reserved by` and the holder's id. On the colleague's own computer it can say `reserved by your other copy`. At the same moment `abcd status` counts the reservation as spent, and `abcd reserve` would give you the issue. The page names neither the end of the reservation nor the age of the view, although `--json` has both and says `expired`. The cause: `reservationLine` in `internal/surface/cli/record_summary.go:49` has words for a released and an unreadable reservation, but none for an expired one, which falls through to `reserved by`. You leave free work alone, or ask somebody who holds nothing. No work is lost. Since v0.18.2. Seen with two people and a reservation of one minute.
