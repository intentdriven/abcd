---
schema_version: 1
id: "iss-2612041751367581"
slug: "abcd-update-says-verified-against-the"
severity: "nitpick"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli"
remedy: "Print '(verified)' after the version in update's up-to-date and updated lines; keep the full detail in --json and the receipt"
resolution: "abcd update's plain lines say verified on their own grey line (from v0.18.0 · verified, or verified beneath Up to date); the checksums and provenance detail stay in --json and --verbose"
impact: fix
resolved_by:
  commit: "2518e927c1ec53ea72f8952af33a4ae3fdf283b8"
---

abcd update says '(verified against the release checksums)' where '(verified)' is enough: the longer wording explains what the person does not need on the line

## Grounds

- pursued: the plain swap and up-to-date receipts read exactly the short form with verified and no checksums wording; a receipt still printing (verified against the release checksums) would show it wrong (TestUpdateReceiptIsTheShortForm, TestUpdateUpToDateReceiptIsTheShortForm)
