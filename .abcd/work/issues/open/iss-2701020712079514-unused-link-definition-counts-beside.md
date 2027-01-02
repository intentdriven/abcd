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

Setup treats a reference definition as used whenever its label shows up between square brackets. links in internal/core/ahoy/readme_own.go tests for the bracketed label alone and never looks at what follows, so `[guide](a.md)` in a sentence also brings in the address of a `[guide]: b.md` line that no reference points to. Setup may then judge a part already present although the rendered page offers no way to that address. Read from the code, not run.
