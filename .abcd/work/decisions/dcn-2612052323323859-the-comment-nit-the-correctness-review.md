---
id: dcn-2612052323323859
slug: the-comment-nit-the-correctness-review
date: 2026-12-05
---
2026-12-05 — The comment nit the correctness review of dash-1204-6's golden update left is deferred to the next change of internal/core/implement/loop/drain_bundle_one_test.go. The test's header says its fixtures were taken from the default branch before bundling, and it should add that the candidate-wordings paragraph was carried into them since. Grounds: the goldens and the test are right as they stand, and editing the comment now would move a head whose preflight is already queued, costing another review pair and preflight for one comment line. Reverse by editing the header on dash-1204-6 before it lands.
