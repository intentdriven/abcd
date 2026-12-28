---
schema_version: 1
id: "iss-2612280328424528"
slug: "guard-comment-omits-a-wrapper-exception"
severity: "nitpick"
category: "documentation"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/scriptguess.go"
remedy: "Name the exception in the comment."
resolution: "The comment names the exception and its open record."
impact: internal
---

The comment at the head of the guard's script guessing file says a project's own wrapper runs, without the exception the command page and the brief name for one that hands a here-string to read.
