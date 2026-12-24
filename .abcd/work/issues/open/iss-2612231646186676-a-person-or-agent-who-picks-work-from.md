---
schema_version: 1
id: "iss-2612231646186676"
slug: "a-person-or-agent-who-picks-work-from"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "Do the reservation half first: word a row with `Reserved` set as \"reserved\", since the mark also covers the person's own other copy, and leave it out of the \"ready to build\" count. Do the same in `placesOf` (`intent_summary.go`), so that `abcd`, `abcd intent` and `abcd spec` agree. No new field; the readiness gate, the pick order and the refusals stay. The open-question and hold half needs a new field on the row and in the JSON and can follow. Test, seen failing first: with two ready intents and another copy's live reservation on the second, `abcd --list` says \"reserved\" under it and `abcd` counts one ready to build."
---

A person or agent who picks work from `abcd --list` can choose an intent that is reserved, and learns it only when `abcd build` refuses with exit 3. The list words it "ready" and the count "ready to build" includes it. `markReserved` puts the reservation on the row and `--json` carries it, but `itemsOf` and `boardListSummary` (internal/surface/cli/board_summary.go) never read it. An intent with an open question or a hold is drawn the same way. The next one up is safe, since it passes over held intents. It is ordinary where more than one copy is at work; minutes are lost and no work. Read in the code; no test was run. Since v0.18.3.
