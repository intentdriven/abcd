---
schema_version: 1
id: "iss-2612161618118571"
slug: "abcd-refuses-to-start-git-below-a-folder"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "the review of the sandbox bundle, 2026-12-16"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/heldlane.go"
remedy: "Say how many folders above the one asked about the unreadable .git entry lies, and that it is not the folder's own, in ErrGitFileUnread's wrapped text (internal/gitutil/heldlane.go), without printing a path; carry that into the four callers' wordings (internal/core/checklist/store.go, internal/core/ahoy/worktree/list.go, internal/core/peers/read.go, internal/core/sweep/deleteproof.go); test each with a readable repository below a folder whose .git is a file of mode 0."
---

abcd refuses to start git below a folder whose own .git file cannot be read, even where a nearer repository has a readable one, and the refusal does not say which file it means. A checkout that works with git, lying below a folder another account owns with an unreadable .git file, gets a message that the .git file saying which repository this folder belongs to cannot be read. The person finds their own .git readable and nothing names the other one. The checklist, the worktree list, the peers scan and the sweep repeat it as the folder's own file.
