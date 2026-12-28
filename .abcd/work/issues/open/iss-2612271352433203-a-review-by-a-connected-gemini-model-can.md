---
schema_version: 1
id: "iss-2612271352433203"
slug: "a-review-by-a-connected-gemini-model-can"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "provider reviews of changes before v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Let abcd set the model's thinking level for a provider that has one, and wait longer than ten minutes for an answer to start by default"
---

A review by a connected Gemini model can end with no usable answer. It has been met mostly on changes whose material is near the 900,000-byte cap on what land review sends, though a smaller change can meet it too. It takes one of two forms: no answer starts within the ten-minute default wait, or the model spends the provider's allowance of answer tokens, largely on reasoning, before it has finished. The refusal names which, the run exits 1 and no return is written, so no review is counted. A person can give the first form up to thirty minutes with --first-byte-wait, and for either can use another reviewer or make the change smaller. One trial at a medium thinking level got a whole answer on a change whose answer had been cut before. iss-2612261346204567 records that the call passes no setting for answer length or reasoning.
