---
id: dcn-2612251644206522
slug: where-the-branch-s-review-sheet-holds-a
date: 2026-12-25
door: two-way
risk: low
reverse: "have the loop write from its state alone, and say on this machine that rounds recorded by hand on a run's branch are not shown"
files: [".abcd/development/specs/open/spc-2612251258288381-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-25 — Where the branch's review sheet holds a round that a run's state does not, the run's pull request takes its text from the sheet. The run still supplies the word for the result, except that Parked takes the place of Passed if, for some role, the newest round on the sheet that the role read was not a pass. The loop gets the text ready-made from the command layer and opens no sheet itself, which leaves decision D2 of itd-2612181318193433 as it was. This narrows dcn-2612251128172157 for that one case. Grounds: the loop would otherwise write its own rounds over a text that holds the hand-recorded one, and criterion 2 of itd-2612161516007424 wants every recorded round.
