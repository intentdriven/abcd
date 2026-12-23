---
id: dcn-2612201912254529
slug: the-away-sentinel-stays-in-abcd-s-own
date: 2026-12-20
on_auto: true
---
2026-12-20 — The away sentinel stays in abcd's own folder under the home directory and is not laid in each user's home itself: abcd does not write outside its own space in a user's home, and one more dotfile in every home is a cost every user pays. The protection the move was meant to add comes instead from the stop check also noticing when a top-level entry it saw in the home folder at the start of the away mode is gone (the 17 Dec delete removed ~/.config whole, which that check would have caught), captured as its own issue. Grounds: the queued choice of 17 Dec (probesafety-1217), decided on auto per dcn-2612201903316220. Reverse by moving the sentinel into the home folder and dropping the issue.
