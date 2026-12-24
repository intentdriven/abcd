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

## Note, 24 December 2026, eleventh round

Seen again on 24 December: between 10:13 and 11:39 GMT one session was brought back for seven turns with nothing new to do, every item waiting for a run or for another session's word, each turn with its whole context, on a day when tokens were short.

## Note, 24 December 2026, twelfth round

On 24 December the stop check counted a branch as owed although its full run was live, started by another session, and brought a session back about nine more times while only runs were pending.

The change to the stop check that is joined here (c39e9ecd31) answers part of both notes: a branch inside the commit of a running preflight, and one that a full gate holds out, count as waiting, and a full run live for an item's own branch at its head counts whichever session of the account started it. Such an item stays listed as owed, and the set reads as waiting only when every item at the limit has live work. It does not cover a wait on another session's word, a records-only preflight, which records no run, or a commit made while a run is queued, so the remedy above still stands.
