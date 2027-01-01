---
schema_version: 1
id: "iss-2612301351228267"
slug: "private-block-reads-as-a-narrow-public"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "seventh round of reviews of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go:61"
remedy: "Keep what visibility setup last wrote the block for, or mark it in the block, so that a change made outside setup is seen and reported as drift, with a test of this shape; or defer it by a recorded decision, since the file alone cannot tell the two blocks apart."
---

The block that private visibility writes, beside the person's own /memory/ line, reads as a public block that is narrow on purpose. With private visibility, .abcd/config.json tracked, no record tracked and /memory/ listed outside the block, the block holds the line for the local folder alone. If visibility then becomes public outside setup (an edit or a merge of .abcd/config.json, or a setup that saved the value and could not write .gitignore), the next run finds the block narrow, reports no drift and does not write /.abcd/. With nothing else to do it says nothing, and git lists new records in a public repository. A change made through setup writes the full line.

v0.19.3 does the same. The change for iss-223, which v0.19.4 ships, keeps it and removes the test that held this shape to the full line.
