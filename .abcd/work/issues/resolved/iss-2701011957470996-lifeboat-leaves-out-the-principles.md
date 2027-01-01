---
schema_version: 1
id: "iss-2701011957470996"
slug: "lifeboat-leaves-out-the-principles"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "check of delivered record features"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/plan.go"
remedy: "pack and restore the principles as a record family, and name what stays out in the omissions"
resolution: "disembark packs the principle files, embark restores them under the existing conflict rule, and the pack names what it leaves out of that folder and the brief. Content was lost without a word; this is no security matter."
impact: fix
---

Hand-written principles never reach a lifeboat: no step of the pack reads .abcd/development/principles/ and no omission mentions the folder, although the decision on the principles family counts it as packed. A repository rebuilt from the lifeboat is missing those pages and nothing tells anyone. The fault is content lost from the record without notice; it is no security matter.
