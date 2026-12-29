---
schema_version: 1
id: "iss-2612230853248952"
slug: "abcd-status-abcd-peers-and-abcd-sweep"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/firstseen.go"
remedy: "Have keepFirstFetched collect the branches that pass its filter and read them through readSeenTips once, with keep set, which keeps the first sightings the same way and falls back to single reads past its size limits. Test: with several ordinary reservation branches, count the git processes of one fetch and expect the number not to grow with the branches."
reported_in: ["https://github.com/intentdriven/abcd/issues/2139"]
---

abcd status, abcd peers and abcd sweep get slower with every reservation branch the checkout holds, because each fetch is followed by a loop that reads the branches one at a time. keepFirstFetched in firstseen.go calls readSeen for each branch, which starts git for-each-ref once and git cat-file twice. abcd land, a build and a drain fetch through the same loop. With the 229 branches of one checkout that is about 690 git processes, and two measurements put the loop at about 4 and about 6 seconds for each full fetch. On git older than 2.44 each object read also reads the configuration first. The view already reads the same tips in one batch through readSeenTips (iss-2610180545134593), and this loop does not use it.

## Figures 2026-12-24, eighth round

On 24 December `abcd status` took 18.8 and 20.7 seconds with 249 reservations on origin. One traced run started 1,130 git processes, 519 of them `cat-file` and 271 `for-each-ref` (measured).

## Note, 25 December 2026

Also reported on 15 December 2026 in https://github.com/intentdriven/abcd/issues/2139. Please credit whoever reported this in the same change that fixes it.
