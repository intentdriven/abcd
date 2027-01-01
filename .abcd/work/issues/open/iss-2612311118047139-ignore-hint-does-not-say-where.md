---
schema_version: 1
id: "iss-2612311118047139"
slug: "ignore-hint-does-not-say-where"
severity: "nitpick"
category: "inconsistency"
source: "impl-review"
found_during: "review of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/banlist_scaffold.go:848"
remedy: "The hint should say that the line goes after the last line of the file, and the comment in gitignore.go should no longer expect the line setup adds to stand only below the block."
---

Two texts about where the line for the private folder stands in .gitignore say too little. The hint for a private store that exists and is not ignored asks to add the line and does not say where, while the hint for a missing stub says after the last line of the file. The comment in gitignore.go on what counts towards a narrow block expects the line setup adds by itself only below the block, though an approved run can append the block after that line.
