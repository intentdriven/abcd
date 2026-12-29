---
id: dcn-2612231300033902
slug: only-a-traced-review-lets-a-change-merge
date: 2026-12-23
reverse: "supersede the intent's D1 and D6 before it is built; nothing reads this until then"
on_auto: true
---
2026-12-23 — Only a traced review lets a change merge with nobody present: on auto the merge gate will count a passing review only when abcd started that reviewer itself or the coding host reported that one of abcd's own reviewer roles ran and gave that verdict on that commit; an untraced review is recorded, says so, and leaves the change to a person's approval. Expected digests of the shipped role files travel in the binary, never in a home-folder store or a live fetch. Decided by the technical facilitator on auto, on the product thinker's request to plan itd-2612231258056955. Grounds: the lab in .abcd/development/research/notes/2026-12-23-traced-reviews-and-cited-records.md recorded two hand-typed files as a passing pair, and found that 112 of 114 loop reviews can already be traced.
