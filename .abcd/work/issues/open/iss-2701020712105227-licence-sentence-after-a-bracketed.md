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

Setup can read the middle of a wrapped sentence as its beginning when the line above stops on an address in angle brackets. unwrapped in internal/core/ahoy/readme_own.go takes any line whose last character is `>` for the end of a block and starts afresh below it. A remark about a third party's terms that wraps at that spot is then matched as a statement about this project, and setup withholds its own licence line. Read from the code, not run.
