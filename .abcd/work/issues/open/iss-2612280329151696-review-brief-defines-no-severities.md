---
schema_version: 1
id: "iss-2612280329151696"
slug: "review-brief-defines-no-severities"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst.go"
remedy: "Rule on a one-line definition of each grade, keep it in one place the capture ledger shares, and print it in the review brief."
---

The return that abcd land --review-brief prints for a landing reviewer asks each finding for a severity of critical, major, minor or nitpick and lets the verdict rest on whether any is critical or major, but says nowhere what the four grades mean, so two reviewers can grade one finding differently and one of them holds the landing.
