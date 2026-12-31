---
schema_version: 1
id: "iss-2612312000433817"
slug: "release-receipts-carry-an-unread"
severity: "nitpick"
category: "process"
source: "agent-finding"
found_during: "small checks after the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/receiptwrite.go"
remedy: "Have abcd launch receipts write print the provenance sentence of each receipt under its gate line, in the dry run and in the write, so that it is read before the receipt is committed; test that a return with a sentence shows it in both outputs. The v0.19.4 receipts stay as cut."
---

Both v0.19.4 review receipts carry a doubled comma in their provenance sentence.

The _reviewProvenance of docs-currency-reviewer.json and of iss35-brief-surface-crosscheck.json under .abcd/work/reviews/53c32f4f35d244152622483d621168804485d431/ reads "over the roll,, with". The receipts were composed by abcd launch receipts write, which copies the provenance field of each return into the receipt as written (internal/core/lint/receiptwrite.go) and checks only its length and its characters. The two returns, prepared by hand for this release, already held the doubled comma, and the dry run does not print the sentence. No verdict or finding is affected.
