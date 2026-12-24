---
schema_version: 1
id: "iss-2612231933526816"
slug: "a-later-abcd-drain-can-pay-again-for-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/receipt.go"
remedy: "Once `RecordsDone` is true, `prBodyParked`, `resolutionTrailers` and `resolutionsSection` list as resolved only issues for which `resolvedIn` is true. Each other one gets a `Refs:` line and a sentence: also fixed, its record still open, close it with `abcd capture resolve`. Do not refuse the receipt: that costs a paid hand-in. Test, seen failing first: a preflight fix round resolving a second open issue must not be announced as resolving it. Fix this before iss-2611101318415625, whose remedy lets a sync receipt name the issues it resolves, which would make this fault common."
---

A later `abcd drain` can pay again for an issue already fixed: the lane's pull request says it is resolved while its record stays open. After a failed preflight, a fix round's receipt may name one more issue in `resolves`. `verifyLaneReceipt` accepts it and `recordReceipt` adds it, but the records commit is already made, so no record moves, and `prBody` still writes `It resolves` and a `Resolves:` line. A sync round past that commit leaves such a record open too. First release v0.18.3. It needs a preflight that fails after the records commit and a second issue fixed in that round; none of 243 kept runs had such a round. A lane made of a bundle cannot reach it. Read in the code; no test was run.
