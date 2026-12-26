---
id: dcn-2612251330480581
slug: an-intent-whose-reported-in-fails-the
date: 2026-12-25
door: two-way
risk: low
reverse: "Have parseIntent hand the error back once more, so that a bad address makes the read of the intents fail."
files: ["internal/core/intent/lifecycle.go", ".abcd/development/intents/planned/itd-2612251109551385-a-person-who-reported-something-hears-of.md", ".abcd/development/specs/open/spc-2612251243108878-a-person-who-reported-something-hears-of.md"]
on_auto: true
---
2026-12-25 — A `reported_in` that the address rule rejects no longer makes the whole intent store unreadable. The intent that holds it is read without an address and carries a mark that says it is malformed, much as a badly written hold does. Four things done to that one intent are refused: planning it, building it, closing it into `shipped/`, and promoting an issue onto it. Each refusal names the rule it fails and leaves the value out. The intent's status reports the fault, and record-lint rejects the record. Issues are treated as before: the ledger leaves out only the record at fault. Grounds: when decision 2 of itd-2612251109551385 counted the cost of refusing a record, it was the loss of that record; the intent store, though, is read as one, so a single pasted link to a comment would have halted every intent command for everyone who pulled it, the kind of outage iss-2608270500198764 recorded. The acceptance criterion that a hand-written record of the wrong shape is refused still holds for the record concerned. The security review of step 1 found this; it was decided on auto while the person was away.
