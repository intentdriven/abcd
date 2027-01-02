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

Setup can take a sample tag, shown by indenting it, for the real end of a folded section. htmlElements in internal/core/ahoy/readme_marker.go pairs tags over a page that still holds its indented code, unlike readOwn, so a `</details>` given as an example is matched with the page's real opening tag. Setup then believes the section stopped at the example, and a part it writes after that point may still sit out of sight within it. Read from the code, not run.
