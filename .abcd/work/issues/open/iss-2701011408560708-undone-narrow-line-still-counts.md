---
schema_version: 1
id: "iss-2701011408560708"
slug: "undone-narrow-line-still-counts"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Count a line above the block only where no later ! line can undo it, judged over the whole text outside the block; test first that such a file is given the declared public lines."
---

A line for the local folder above the abcd block still counts toward reading that block as narrow on purpose after a ! line below the block has undone it. effectiveVisibilityEntries looks for the line only in the text above the block (internal/core/ahoy/gitignore.go:88-97), so it never sees the ! line. With public visibility and a tracked file below .abcd/, setup then leaves /.abcd/ out on the strength of a line git no longer obeys, while the rewrite still puts the line of the local folder back into the block.
