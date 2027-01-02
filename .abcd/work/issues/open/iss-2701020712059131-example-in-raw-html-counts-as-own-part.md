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

Setup can mistake a sample typed into a `<pre>` element for something the owner has put on the page. readOwn in internal/core/ahoy/readme_own.go removes Markdown code and comments before it looks, but leaves the contents of such HTML elements in place. A badge, a link or a licence statement quoted there for the reader to copy is then enough for setup to hold back its own. Read from the code, not run.
