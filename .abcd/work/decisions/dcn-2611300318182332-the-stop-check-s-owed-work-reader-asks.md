---
id: dcn-2611300318182332
slug: the-stop-check-s-owed-work-reader-asks
date: 2026-11-30
---
2026-11-30 — The stop check's owed-work reader asks land's own stacked check through one exported function, landing.SharesCommitsContext (whether two heads share a commit not on the default branch, read as stored, bound to a context), which land's sharesCommits now calls after its fetch; land's listing and fetch stay unexported. Grounds: iss-2611262226253325; autonomy already imports landing and already reads the same armed-or-queued listing (claim.ArmedPullRequestsQuery) under its own deadline, so only the share test was missing, and land's listing and fetch run unbounded over the network, which the stop check's time budget forbids. Reverse: if a third caller needs the whole listing-and-share step, move stackedOn behind a context-bound forge seam and have both call it.
