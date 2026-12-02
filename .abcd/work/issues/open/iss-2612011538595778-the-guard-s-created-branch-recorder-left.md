---
schema_version: 1
id: "iss-2612011538595778"
slug: "the-guard-s-created-branch-recorder-left"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "fixing iss-2612011425290581"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy"
remedy: "Find the command that cut docscur-1201b and why recordCreatedBranches recorded nothing for it (a hook that did not run, a form guard.BranchActs misses, or awayCopyRoot or RecordCreated returning early), then add a guard test that runs that exact command line from inside a store worktree and expects the branch recorded under the session copy's key."
---

The guard's created-branch recorder left no record of docscur-1201b, which a sub-agent cut with git switch -c inside the docscur-1201 store worktree on 2026-12-01, so the away mode could tell it was this copy's only through the worktree store's start record (iss-2612011425290581). It was not keyed on the worktree's own copy key: the away store holds one created-branch list, the main checkout's, which names docscur-1201 and guard-unreadable-1201 but not docscur-1201b, and the docscur-1201 worktree has no copy key, which a record under it would have minted. So nothing was recorded under any key. Why is unconfirmed: the pre-tool hook may not have seen the command (run from a script file, or a call that bypassed the hook), or the command took a form guard.BranchActs does not read; no transcript holding the command was found.
