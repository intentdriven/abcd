---
schema_version: 1
id: "iss-2701020712105227"
slug: "licence-sentence-after-a-bracketed"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/readme_own.go"
remedy: "End a paragraph only at a line that ends in an HTML tag, not in a bracketed address; a test wraps a sentence about bundled icons after such an address and finds the licence line still offered."
---

A README licence sentence on the line after one that ends in a closing angle bracket counts as the project's own. The paragraph joiner the sentence pattern reads through, in internal/core/ahoy/readme_own.go, ends a paragraph at any line ending in that character, so a sentence about something else that wraps after a bracketed address is read as opening there. Read from the code, not run.
