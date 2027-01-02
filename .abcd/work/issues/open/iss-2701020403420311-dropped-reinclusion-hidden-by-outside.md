---
schema_version: 1
id: "iss-2701020403420311"
slug: "dropped-reinclusion-hidden-by-outside"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_line.go"
remedy: "Count a ! line as still standing only where the file keeps it after every line it takes back; test first a ! line in force in the block with an overridden copy outside, and expect it named."
---

A rewrite of the abcd block in .gitignore can take out a ! line without naming it. The same ! line stands twice: in the block, where it is in force, and outside it, at a place where it has no effect, as where a later line overrides it. The rewrite takes the one in the block out, and reInclusionsGone (internal/core/ahoy/ignore_line.go) asks only whether the same text still stands somewhere in the file, finds the other copy and leaves the line out of the report. Files the person had brought back are hidden again without a word; nothing is uncovered. iss-2701011409014101 is the neighbouring case in the same function, where a doubled line is named twice.
