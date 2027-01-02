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

reInclusionsGone can fail to report a ! line that a rewrite of abcd's block in .gitignore removed. It happens when the file holds that line a second time outside the block, in a spot where it achieves nothing because a later line overrides it, while the copy inside the block is the one git obeys. After the rewrite the inner copy is gone. The function (internal/core/ahoy/ignore_line.go) only looks for the text anywhere in what remains, is satisfied by the idle copy and names nothing. So files the person had un-ignored drop out of git's view again and the report is silent about it; no file becomes newly visible. iss-2701011409014101 concerns the same function from the other side: there a doubled line is named two times.
