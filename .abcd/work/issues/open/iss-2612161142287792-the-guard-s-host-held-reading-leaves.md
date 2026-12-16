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
remedy: "refuse as unreadable a line continuation straight after the process id in double quotes, one straight after a less-than sign another follows, an escaped double quote between backticks in a double-quoted string inside a brace expansion in an unquoted here-document's body, and a quoted operand that an arithmetic builtin or test evaluates while it holds a subscript with a substitution, each with a fail-first row in TestHostHeldShapes and a plain row for its everyday neighbour"
refines: [iss-2612141004131844]
---

the guard's host-held reading leaves four crafted forms unread, each needing a line written to fool it, so they wait here under dcn-2612161022324869: the process id, a line continuation, then an open paren inside double quotes, which bash joins and reads as a substitution while the reading takes the process id whole and the paren as a character; a here-document operator split by a line continuation between its two angle brackets, which both shells join and read as a here-document while the reading sees two redirections and reads the body lines as commands, so an apostrophe in the body opens a single-quoted run over the lines after the delimiter; a brace expansion in an unquoted here-document's body, which the reading walks byte by byte, so a double-quoted string inside it is not read as one and the backticks in that string are read with the backslash kept before a double quote, while zsh reads the string and takes the backslash off, so an apostrophe between two escaped quotes opens, for the reading, a single-quoted run over a delete after it; and a quoted operand that an arithmetic test or builtin evaluates, such as a single-quoted `a[…]` holding a substitution beside `-eq` inside `[[ … ]]` (and, likely, after `let` or in a `typeset -i` value), where both zsh 5.9 and bash 5.3 run the substitution in the subscript while the reading takes the quoted text as data. The last form is not one the shells read apart, and the same text reached through a variable (`x='a[…]'; [[ $x -eq 1 ]]`) is out of any text reading's reach, so closing only the literal operand would leave its neighbour open. zsh's subscript straight after an unbraced parameter name, listed here before, is now refused, with the chained subscript, the offset and length of a brace expansion and an assignment's subscript
