---
id: dcn-2612061724299393
slug: the-ruthless-nit-on-selfopt-1206-s-merge
date: 2026-12-06
---
2026-12-06 — The ruthless nit on selfopt-1206's merge head 7942810dd (TestLaunchDryRunListsTheCutsBlockers pins only the blockers-present summary fact, not the zero-blockers fact or the Run precedence against a refused cut and stale markers) is deferred to the post-cut leftover bundle with the land-warning and board halves of iss-2612060937498377. Grounds: the shipped behaviour was reviewed correct, and a test-only change now would void the head's pair and preflight while tokens are the constraint. Reverse by adding the two assertions on selfopt before its preflight.
