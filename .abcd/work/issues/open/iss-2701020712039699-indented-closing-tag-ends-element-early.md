---
schema_version: 1
id: "iss-2701020712039699"
slug: "indented-closing-tag-ends-element-early"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/readme_marker.go"
remedy: "Blank indented code in htmlElements as readOwn does; a test with a closing details tag shown as indented code inside a details block finds the part placed after the block."
---

A closing tag written inside indented code ends the owner's HTML element too early when setup places a README part. htmlElements in internal/core/ahoy/readme_marker.go reads the page with fenced code, comments and code spans blanked but not indented code, so a part can be placed inside a collapsed block. Read from the code, not run.
