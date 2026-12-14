---
schema_version: 1
id: "iss-2612131807108248"
slug: "the-receipt-writer-added-by"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/launch.md"
remedy: "Let the writer write ahead-of-cut receipts: accept a HEAD on the default branch whose newest CHANGELOG version is tagged when the pass is named as ahead of the cut (for example a --ahead flag, or keying the directory on the commit read rather than on a roll), keep the cut-day roll check for the roll itself, and make commands/launch.md's ahead-of-cut section name the writer instead of leaving the receipts to hand composition; a test writes an ahead-of-cut receipt on a tagged default-branch tip and has launch receipts --carry move it on cut day."
---

The receipt writer added by iss-2612130843500460 (launch receipts write, internal/core/lint/receiptwrite.go on branch receipts-1213) refuses any HEAD that is not an untagged roll, yet commands/launch.md's section on running the passes ahead of the cut tells the facilitator to run both passes against the default branch's tip and commit their receipts under that commit's directory. On the default branch the newest CHANGELOG version is always already tagged, so the writer refuses there and those ahead-of-cut receipts are still composed by hand, the work iss-2612130843500460 set out to remove; the release protocol step's line that no receipt is written by hand holds only on cut day.
