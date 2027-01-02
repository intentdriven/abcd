---
schema_version: 1
id: "iss-2701020403106852"
slug: "owed-retrospectives-cut-at-forty-unsaid"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/owed.go"
remedy: "Have Owed say that the walk was cut and show it in the board line and the JSON; test first with more than 40 releases that the line says older releases were not read. The limit can go instead once iss-2612230006447622 makes the walk cheap."
---

In a repository whose oldest retrospective lies more than 40 releases back, bare abcd leaves out any release behind the newest 40 that still owes one, and nothing says the walk was cut. reflect.Owed lowers its starting point to the 40th newest tag (internal/core/reflect/owed.go) and returns only the names, so neither the board line nor its JSON can say that older releases were not read. commands/launch.md states the limit, but the line a release cut prints still says the board names the release until its retrospective is written. A person loses the reminder for a very old release. Read in the code, not run.
