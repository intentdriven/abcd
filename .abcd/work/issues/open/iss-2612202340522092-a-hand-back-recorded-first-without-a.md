---
schema_version: 1
id: "iss-2612202340522092"
slug: "a-hand-back-recorded-first-without-a"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "review-of-stophold-1220"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/record.go"
remedy: "When AddHandBack finds the same branch and head, store a note the existing entry lacks (or replace an empty one), and pin it with a test that hands back plainly and then with a conflict note."
---

AddHandBack keeps one entry for each branch and head and ignores everything a later call carries for that pair, the note included. A conflict note is stored only when it comes with the first entry, so the record can lack the note the person needs about a pull request the forge reports as conflicting.
