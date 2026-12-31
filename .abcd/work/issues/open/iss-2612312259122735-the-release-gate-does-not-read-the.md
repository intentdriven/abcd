---
schema_version: 1
id: "iss-2612312259122735"
slug: "the-release-gate-does-not-read-the"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "review of the findings repairs"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/receiptwrite.go"
remedy: "Have the gate require the counts from a new schema version of the release-gate manifest on"
---

The release gate does not read the checker counts in a receipt already kept: it admits a cross-check receipt whose checkers are absent or are not the manifest's number, where the receipt writer would refuse such a return
