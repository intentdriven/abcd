---
schema_version: 1
id: "iss-2701020712059131"
slug: "example-in-raw-html-counts-as-own-part"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "setup repairs, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/readme_own.go"
remedy: "Blank the content of pre, script, style and textarea blocks before the owner's words are read; a test with a badge shown inside pre finds the badge still offered."
---

An example inside a raw HTML block, such as a pre element, counts as the owner's own README part. readOwn in internal/core/ahoy/readme_own.go blanks code and comments only, so a badge, link or licence sentence shown as an example withholds that part. Read from the code, not run.
