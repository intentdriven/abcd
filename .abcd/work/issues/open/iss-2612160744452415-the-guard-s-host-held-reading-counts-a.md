---
schema_version: 1
id: "iss-2612160744452415"
slug: "the-guard-s-host-held-reading-counts-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "let an opening brace open a group after the reserved words that start a command (then, do, else, elif, if, while, until, a bang, time) as well as at a command's start, with a fail-first row in TestHostHeldShapes for a group opened after then inside a redirected outer group"
---

the guard's host-held reading counts a brace group as opened only when its opening brace is the first word of a command, so a group opened after then, do, else, a bang or time is never open in the reading: its closing brace closes the group around it early, the outer group's redirection marks none of its later commands, and a printf of text holding a command substitution opener inside an outer brace group that also holds an if with an inner group, the whole group redirected into a file, reads clean though both shells accept and run it
