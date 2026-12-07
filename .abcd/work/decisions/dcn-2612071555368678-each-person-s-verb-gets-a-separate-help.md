---
id: dcn-2612071555368678
slug: each-person-s-verb-gets-a-separate-help
date: 2026-12-07
door: two-way
risk: low
files: ["internal/core/surface/phrases.go"]
on_auto: true
---
2026-12-07 — Each person's verb gets a separate help phrase in the surface manifest (internal/core/surface/phrases.go, at most 36 characters) rather than a split of its sentence at the colon, since every doing clause runs past the 36 columns a 52-column row leaves; the phrase stays out of the command-tree snapshot and the plugin pages, which keep reading the sentence, and the root flags' phrases sit in the cli front door beside the help that draws them.
