---
schema_version: 1
id: "iss-2612030838336459"
slug: "abcd-land-keeps-a-landing-report-for-a"
severity: "minor"
category: "drift"
source: "drift-detection"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "keep the report only after origin's URLs are read again unchanged, and say on the land page that the store keeps the newest 200 reports"
resolution: "land keeps the report only after origin's URLs are read again unchanged; land.md says so and names the 200-report cap"
impact: fix
---

abcd land keeps a landing report for a head it then refuses to push because the preflight rewrote origin's URLs
