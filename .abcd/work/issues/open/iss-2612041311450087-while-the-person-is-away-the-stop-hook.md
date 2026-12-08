---
schema_version: 1
id: "iss-2612041311450087"
slug: "while-the-person-is-away-the-stop-hook"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "away-mode run 4 Dec, waiting on a peer account's release hold"
origin: researcher-authored
production_mode: hand-written
remedy: "Let a queued step, or a recorded wait on a named peer hold, take its item out of the owed set the hook enforces until the hold or queue entry changes, and say so in the hook's line"
refines: [iss-2611260001393033, iss-2611171639097165]
---

While the person is away, the stop hook names the same owed item at every turn's end and refuses to release the turn once the set has not moved over two wakes, even when the item waits on a peer account's declared release hold and has been queued with abcd mode queue; the session can only answer the hook again, spending a turn each time, with nothing it is allowed to move.
