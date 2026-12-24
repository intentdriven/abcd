---
schema_version: 1
id: "iss-2612230003527090"
slug: "a-release-review-receipt-can-say-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/launch_receipts_write.go"
remedy: "Give --read no default: refuse with exit 2 when it is missing, and accept HEAD's own sha when the reviewers did read it. Print which commit the reviewers read as the first line of the dry run and of the write. Put --read in the registered example (core/surface/examples.go) and the usage line, and change the two tests that pin the call without it. dcn-2612131315480240 holds the rule for a carried receipt."
---

A release review receipt can say the reviewers read a commit they never saw. A reviewer's return names no commit, so abcd launch receipts write learns it only from --read, and without that flag it records HEAD. In the printed protocol the reviews run before the release commit, so HEAD is not what they read. With the default the receipt also skips the check that later commits did not touch what the reviewers judged, and nothing after it can tell. The next cut then works out its owed docs review from the wrong commit. Every protocol text does tell the cutting session to pass --read, so it takes one omission.
