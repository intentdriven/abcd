---
schema_version: 1
id: "iss-2612160630472491"
slug: "the-shell-guard-s-host-held-reading-let"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "heldread-1216 build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "refuse an apostrophe inside a double-quoted arithmetic or parameter expansion as unreadable, with a test that puts one before a delete"
resolution: "1ade3bf490 refuses an apostrophe inside a double-quoted expansion as unreadable, with a test whose line puts one before a delete"
impact: fix
---

The shell guard's host-held reading let a delete through unheld when a lone apostrophe sat inside a double-quoted arithmetic expansion earlier on the line: the apostrophe opened a quote that swallowed the rest of the command, so a later recursive delete of a variable path was read as part of a quoted string and the line was judged clean.

The same miss stood with the double quotes taken away: shells read arithmetic as if double-quoted wherever it stands, so a delete between two apostrophes in an unquoted arithmetic expansion, an arithmetic command or an unquoted here-document body ran while the reading passed over it. A second review round found it, and a follow-up commit on the same branch refuses an apostrophe in any arithmetic as unreadable.

A third round found two siblings. A double quote in arithmetic is a character to zsh and opens a string to bash, so a delete between two double quotes in unquoted arithmetic ran under zsh while the reading took it for text; a double quote whose string runs over a close paren or a command's end is now refused. And square-bracket arithmetic was never read as arithmetic, so a delete between two apostrophes in it ran under both shells.

A fourth round found that a hazard list kept missing characters: an open paren in a double-quoted span in arithmetic, or an escaped one, is counted by zsh, which then reads a subshell and runs its text. Arithmetic is now read as an allowlist (dcn-2612160929506311): a double-quoted span reads on only when it holds word characters, spaces, parameters and substitutions, and a backslash or an apostrophe in arithmetic is unreadable. Square-bracket arithmetic, and a dollar sign before a line continuation, are refused where a reader meets them live, at every depth, an eval's text and a shell's string included; single-quoted and escaped text, where no shell expands them, reads on.

A fifth round found the same hiding behind an escaped dollar inside backticks, which the shell unescapes before it reads, behind a line continuation between the two parens of an arithmetic opener, behind the process id before a paren, and in an apostrophe inside a brace expansion's subscript, which zsh reads as arithmetic. Backtick text is now read with the shell's escapes taken off, and the other three forms are refused where a reader meets them live. The reading refuses the forms named in these records; under dcn-2612161022324869 the guard is a mistake filter, not a boundary, and a form that needs a line written to fool it is recorded as an open issue rather than held against this fix.

A sixth round found an everyday line the fifth left: backticks opening directly in a double-quoted string, where both shells also take the backslash off an escaped double quote, so an apostrophe between two such quotes hid a delete after it. The reading now takes that backslash off there and refuses an escaped double quote between backticks in a brace expansion within double quotes, where zsh takes it off and bash does not.
