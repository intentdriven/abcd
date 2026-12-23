---
id: dcn-2612230902306984
slug: finished-branches-that-wait-for-the-same
date: 2026-12-23
door: two-way
risk: low
reverse: "Land each finished branch alone again; no code or setting depends on this rule."
on_auto: true
---
2026-12-23 — Finished branches that wait for the same gate may land as one hand-made bundle. This narrows dcn-2611241524134600, which kept one change for each landing. That rule still holds where nothing waits: a branch is never held back to fill a bundle. The rule. A bundle takes at most four branches that carry code; branches of records alone may join it. Each member is finished and reviewed before it joins, or is named to the bundle's reviewers as new to them. The combined head gets one review pair, one full preflight and one pull request, merged with merge commits so that every resolved_by commit stays reachable. A change that must stay private, or that waits for a release, never joins. When the preflight fails, the member the failing test names is fixed in the bundle or taken out; the bundle is split only when the log names no member. Grounds. In December 2026 a code change met the full race tests three times, with a local median of 75 to 109 minutes, and full runs queued behind each other on one computer with two accounts. The three costs the earlier decision names remain, and each is bounded here. Reservations are held no longer, because members join only when finished. A bundle fails whole more often than a single branch: about 28 in 100 local full runs failed on a test in that period, nearly always on one test, which is why the member is fixed in place and why four is the limit. A revert stays fine-grained, because each member is a merge commit of its own. The drain's own bundles (itd-2611201450052326) and the merge queue's grouping are unchanged.
