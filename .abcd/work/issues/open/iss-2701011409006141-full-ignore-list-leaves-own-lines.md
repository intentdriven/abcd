---
schema_version: 1
id: "iss-2701011409006141"
slug: "full-ignore-list-leaves-own-lines"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_line.go"
remedy: "Use shownPatterns for the list of lines; test first that a line written by hand comes back in quotation marks."
---

The full list behind the question about the /.abcd/ line shows lines that abcd does not write without quotation marks, unlike the question itself. IgnoreLineInFull passes the lines through safeNames alone (internal/core/ahoy/ignore_line.go:407-409), where the question and the gap use shownPatterns. A line that the repository wrote can then read as part of the words of abcd.
