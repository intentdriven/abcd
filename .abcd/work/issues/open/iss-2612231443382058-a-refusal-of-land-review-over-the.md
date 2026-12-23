---
schema_version: 1
id: "iss-2612231443382058"
slug: "a-refusal-of-land-review-over-the"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the provider review change, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Carry the check's stale-intake warning into what land review prints, on a refusal and on a pass, with one test."
---

A refusal of land review over the embargo check does not say when the store's last intake is more than a day old. The embargo check's own command warns of it, since a report made after that intake is not yet in the set, but the review prints only the check's note, and a review that passes says nothing about the age either. So a person can send material naming a new private report without knowing the store is behind. Any project that abcd manages and that receives security reports meets the same.
