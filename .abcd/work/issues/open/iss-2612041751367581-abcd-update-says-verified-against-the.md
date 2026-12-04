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
---

abcd update says '(verified against the release checksums)' where '(verified)' is enough: the longer wording explains what the person does not need on the line
