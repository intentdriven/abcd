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
remedy: "refuse as unreadable a line continuation straight after the process id in double quotes, one straight after a less-than sign another follows, an apostrophe in a square bracket straight after an unbraced parameter name, and an escaped double quote between backticks in a double-quoted string inside a brace expansion in an unquoted here-document's body, each with a fail-first row in TestHostHeldShapes and a plain row for its everyday neighbour"
refines: [iss-2612141004131844]
---

the guard's host-held reading leaves four crafted forms unread, each needing a line written to fool it, so they wait here under dcn-2612161022324869: the process id, a line continuation, then an open paren inside double quotes, which bash joins and reads as a substitution while the reading takes the process id whole and the paren as a character; a here-document operator split by a line continuation between its two angle brackets, which both shells join and read as a here-document while the reading sees two redirections and reads the body lines as commands, so an apostrophe in the body opens a single-quoted run over the lines after the delimiter; and zsh's subscript straight after an unbraced parameter name, whose bracket text zsh reads as arithmetic, where an apostrophe may be read apart by the two shells; and a brace expansion in an unquoted here-document's body, which the reading walks byte by byte, so a double-quoted string inside it is not read as one and the backticks in that string are read with the backslash kept before a double quote, while zsh reads the string and takes the backslash off, so an apostrophe between two escaped quotes opens, for the reading, a single-quoted run over a delete after it
