---
schema_version: 1
id: "iss-2612301606337872"
slug: "the-list-of-a-repository-s-working-trees"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "review of the branch that hands a build's review to Codex"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/home.go"
remedy: "repositoryTrees returns an error where a link file or the worktrees folder is there and cannot be read, and keeps returning a shorter list only for what is absent; a test damages each and sees the error."
---

The list of a repository's working trees comes out shorter, with no error, when part of the git folder is damaged: a linked worktree whose commondir file cannot be read names no other tree, and a shared worktrees folder that cannot be read names the main checkout alone. A caller that holds programs outside those trees then works from a partial list and is not told so.
