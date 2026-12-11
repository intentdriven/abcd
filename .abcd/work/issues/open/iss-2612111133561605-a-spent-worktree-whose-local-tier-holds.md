---
schema_version: 1
id: "iss-2612111133561605"
slug: "a-spent-worktree-whose-local-tier-holds"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "sweep --apply after the v0.18.3 cut, 11 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/notes.go"
remedy: "Archive a non-text notes file by its name, size and digest only, without its contents, and say so on the row, so a spent worktree with such a file is still cleared; keep the refusal only for a file that is text and fails redaction."
---

A spent worktree whose local tier holds a file that is not text can never be cleared by abcd sweep --apply. The store's prune archives the worktree's notes before removing it and refuses a file the redaction pass cannot read as text, so the worktree is kept and the sweep exits 2 with part of it refused, every time it runs. Seen on 11 Dec: build-findings-1125 holds .abcd/.work.local/logs/findings-r3-green.txt, a binary file, and was kept while 152 other spent items were cleared. The refusal names the file but no way past it, so the only way out is a hand delete of a file in a worktree the agent did not make.
