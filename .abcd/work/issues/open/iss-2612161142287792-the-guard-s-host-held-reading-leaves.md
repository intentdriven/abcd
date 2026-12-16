---
schema_version: 1
id: "iss-2612161142287792"
slug: "the-guard-s-host-held-reading-leaves"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "refuse as unreadable a line continuation straight after the process id in double quotes, one straight after a less-than sign another follows, and an apostrophe in a square bracket straight after an unbraced parameter name, each with a fail-first row in TestHostHeldShapes and a plain row for its everyday neighbour"
refines: [iss-2612141004131844]
---

the guard's host-held reading leaves three crafted forms unread, each needing a line written to fool it, so they wait here under dcn-2612161022324869: the process id, a line continuation, then an open paren inside double quotes, which bash joins and reads as a substitution while the reading takes the process id whole and the paren as a character; a here-document operator split by a line continuation between its two angle brackets, which both shells join and read as a here-document while the reading sees two redirections and reads the body lines as commands, so an apostrophe in the body opens a single-quoted run over the lines after the delimiter; and zsh's subscript straight after an unbraced parameter name, whose bracket text zsh reads as arithmetic, where an apostrophe may be read apart by the two shells
