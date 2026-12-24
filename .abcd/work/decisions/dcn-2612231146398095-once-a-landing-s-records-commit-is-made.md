---
id: dcn-2612231146398095
slug: once-a-landing-s-records-commit-is-made
date: 2026-12-23
on_auto: true
---
2026-12-23 — Once a landing's records commit is made, an issue of a run with members is not handed back alone: the receipt is refused, and the refusal names the two ways out, a fix on top of the branch, or a hand-back of every issue the run still holds. Today two checks ask for opposite things there: one wants the issue's fix off the branch, the other wants the records commit that stands on it kept, so the implementer is refused whatever it writes and no message says what would pass. Grounds: the records commit already files that issue as resolved by the fix, so a revert on top would leave a record that claims a fix the branch no longer has, and redoing the records at that stage would reopen what the reviewers passed. The cost is that the run's other issues go back with it; their commits are saved with the lane's (dcn-2612231123375374), so the work is not lost. Reverse it by letting the receipt carry a revert and having the landing make its records commit afresh for the issues that remain (iss-2612230902078904).
