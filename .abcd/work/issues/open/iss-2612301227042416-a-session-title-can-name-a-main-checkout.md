---
schema_version: 1
id: "iss-2612301227042416"
slug: "a-session-title-can-name-a-main-checkout"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the repository name in session titles"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sessionname/repository.go"
remedy: "Name the main checkout only where its own worktree entry points back to the folder, and do not ask git again at every prompt of a session outside a repository."
---

A session title can name a main checkout the folder is not a worktree of, and a session outside any repository asks git again at every prompt. The main checkout is named from the folder's own link files, without its worktree entry being checked, so the name in a title is not proven to be that of a repository the folder belongs to. A title that names no repository also makes each later prompt ask git again, inside the one second the version check shares.
