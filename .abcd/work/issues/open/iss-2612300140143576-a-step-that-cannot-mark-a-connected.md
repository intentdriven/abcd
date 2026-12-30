---
schema_version: 1
id: "iss-2612300140143576"
slug: "a-step-that-cannot-mark-a-connected"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "second repairs of steps 4 and 5 of spc-2612281014127771"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_review.go"
remedy: "Have a later step find the counted sum for the place and hold the review instead of setting a new sum aside, which needs a new field in the run state."
---

A step that cannot mark a connected review's place and cannot give its sum back leaves no trace of the sum on the place. It takes a provider block with no key but with a spending figure, the run lock busy past the step's patience and a ledger that cannot be written. Nothing is sent. The sum stays booked and is charged whole once the process ends, the place stays waiting, and a later step may set another sum aside for the same review. Only the person's own figure for that block bounds it.
