---
schema_version: 1
id: "iss-2701010346432463"
slug: "abcd-landings-takes-the-first-of-two"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the embark id rule"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landings/landings.go"
remedy: "Where two files carry the id, take the one the drain reads its rule from, and leave the path empty where that does not settle it."
---

abcd landings takes the first of two decision files under one ADR number as the rule that admitted a merge, so where two files share that number the row can give the path of the one that did not.
