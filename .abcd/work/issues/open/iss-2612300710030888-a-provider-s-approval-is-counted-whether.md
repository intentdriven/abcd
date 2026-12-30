---
schema_version: 1
id: "iss-2612300710030888"
slug: "a-provider-s-approval-is-counted-whether"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "repairs to abcd land review codex after its first reading"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Apply the same measure in the shared check that the Codex route applies: a SHIP counts only where the answer, outside its verdict and outside lines that repeat the request, names a file the change touches"
---

A provider's approval is counted whether or not it says anything of the change: abcd land review judges a connected provider's SHIP by the verdict line alone, so an answer that names no file the change touches passes as a review
