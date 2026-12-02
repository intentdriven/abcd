---
id: dcn-2611290200251673
slug: a-drive-s-hand-back-notes-store-is
date: 2026-11-29
---
2026-11-29 — A drive's hand-back notes store is judged for absence before its directories, as the rules loader judges a file in the account's abcd folder: readHandBackNotes first looks at the store's full path, following links, and a store not there (not found, or a level that is not a directory) reads as no notes and no line, even when ~/.abcd.noindex is a symbolic link. Only a store that is there behind a link is refused, and named, as before; a store the account cannot search is still named rather than read as absent, so the notes reader stays loud where the rules loader is quiet. Grounds: a dotfiles-symlinked ~/.abcd.noindex holding no store had every move of abcd drain name a refusal for notes that could never have been written there, since the writer refuses the same link; AGENTS.md states the rule the loader keeps, and one rule for every reader of that folder is what stops it drifting per reader. Reverse by removing the Lstat before fsutil.OpenHomeDeclarationScope in readHandBackNotes in internal/core/implement/loop/drain_notes.go, which names the link again on every move.
