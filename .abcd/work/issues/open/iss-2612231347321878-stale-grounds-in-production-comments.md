---
schema_version: 1
id: "iss-2612231347321878"
slug: "stale-grounds-in-production-comments"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "lab-261223120903-e1a91f2"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reading/scope.go"
remedy: "Read each of the 40 against the record that replaced its ground: where the rule lives on, cite the successor; where it does not, fix the code or file what it breaks. The check planned in itd-2612231258074417 lists them and holds the number down until then."
---

Forty comments in production Go rest on a decision or intent that has been superseded, as if it still held. A lab scan of the tree at e1a91f2ac7 found 19 superseded records cited there; read by hand, 58 citations split into 40 that rest on 13 of the records and 18 that are examples, lineage or name the successor. internal/core/reading/scope.go gives adr-58 as the ground for one rule, beside a brief invariant, and adr-2609021016286571 superseded adr-58. For the four records read, a successor exists; whether each rule lives on in its successor was not checked for all 40.
