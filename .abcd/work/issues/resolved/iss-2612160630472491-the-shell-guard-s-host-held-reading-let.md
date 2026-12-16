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
