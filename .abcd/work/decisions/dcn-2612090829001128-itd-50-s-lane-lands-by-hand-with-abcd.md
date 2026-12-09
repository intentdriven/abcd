---
id: dcn-2612090829001128
slug: itd-50-s-lane-lands-by-hand-with-abcd
date: 2026-12-09
on_auto: true
---
2026-12-09 — itd-50's lane lands by hand with abcd land at 0180b085a98a, outside the build loop. The loop's landing commit 43545a935 moved itd-50 to shipped/, the lane's own doc test read planned/ only, so the lane preflight failed; the one-line test fix committed on top passed preflight, and implement step refuses any branch past its landing head with no fix route. Grounds: the change itself passed four reviewers at round 4 and the fix gets its own review pair before landing. Reverse: revert the merge and rerun the build loop from a fresh run.
