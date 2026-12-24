---
schema_version: 1
id: "iss-2612202340530381"
slug: "the-default-ref-s-name-goes-into-a"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "review-of-stophold-1220"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Cut the ref name to a short bound before building the note, so the object name and the time always fit inside the cap, and test with a 400-byte ref name."
---

A hand-back note carries the default ref's name with no bound of its own, while the note as a whole is cut at 500 bytes. The default branch's object name and the time the ref last moved, the parts the person compares against, follow the name, so the cut can remove them.
