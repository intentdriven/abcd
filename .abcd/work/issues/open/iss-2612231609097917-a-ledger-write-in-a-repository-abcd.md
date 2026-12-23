---
schema_version: 1
id: "iss-2612231609097917"
slug: "a-ledger-write-in-a-repository-abcd"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lane B, the README first-run test"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/alloc.go"
remedy: "Have ahoy install write an ignore entry for the ledger's lock file, or keep the lock in the local tier that is ignored already."
---

A ledger write in a repository abcd manages leaves .abcd/work/issues/.iss-alloc.lock untracked: ahoy install writes no ignore entry for it, so git add -A commits it, and merging that branch into a checkout that holds its own untracked copy is refused until the empty file is removed. The README's first-issue steps lead there when both forms are used and everything in the worktree is committed.
