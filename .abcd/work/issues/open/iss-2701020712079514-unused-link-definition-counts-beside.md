---
schema_version: 1
id: "iss-2701020712079514"
slug: "unused-link-definition-counts-beside"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/readme_own.go"
remedy: "Count a definition only where a reference uses it, a bracketed label not followed by an opening parenthesis; a test with an unused definition beside an inline link of the same text finds it not counted."
---

A README link definition nobody uses counts as a link when its label is also the text of an inline link. links in internal/core/ahoy/readme_own.go looks for the label in square brackets anywhere in the prose, which the text of an inline link also matches, so setup can take a part to be the owner's own. Read from the code, not run.
