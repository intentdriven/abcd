---
id: dcn-2612251128172157
slug: a-run-writes-the-rounds-block-from-its
date: 2026-12-25
door: two-way
risk: low
reverse: "Build the block once, at opening, from the review sheet alone."
files: [".abcd/development/intents/planned/itd-2612161516007424-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-25 — The block of rounds has two sources. A run composes it from the state it keeps itself; abcd land composes it from the review sheet of the branch, handed down by the command layer. So the loop's one tie to the sheets remains the writer it already has, and D2 of itd-2612181318193433 is not touched. Each round that comes after the first writing leads to a new writing ahead of the queue. Grounds: a sheet does not record the rounds each model built for, and a block composed once, at opening, would lack whatever rounds a later sync brings when the pull request no longer merges cleanly with the default branch. A failed CI run brings none: the loop cannot repair one and merely arms the head it had, so any review of a repair made by hand is recorded on the sheet and nowhere else (dcn-2612251644206522). Corrected on 25 December 2026, where this record had claimed that failed CI runs add rounds. Taken on auto in the person's absence, and theirs to review when they plan itd-2612161516007424.
