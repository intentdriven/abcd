---
schema_version: 1
id: "iss-2701011409014101"
slug: "doubled-re-inclusion-reported-twice"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_line.go"
remedy: "Skip a pattern that is already collected; test first that a doubled ! line is named once."
---

A ! line that stands twice in the abcd block is named twice in the report of the lines setup took out. reInclusionsGone walks the patterns of the block without passing over repeats (internal/core/ahoy/ignore_line.go:519-524).
