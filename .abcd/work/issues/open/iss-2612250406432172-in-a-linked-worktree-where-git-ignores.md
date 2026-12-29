---
schema_version: 1
id: "iss-2612250406432172"
slug: "in-a-linked-worktree-where-git-ignores"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "build of iss-2612232149566399 step 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_occupancy.go"
remedy: "Ask git about a record path in the guard hook for a linked worktree too, after settling what the hook does where git cannot answer: the verbs refuse there, the hook lets through what it cannot judge, and the ask costs a git call for each record written."
refines: [iss-2612232149566399]
---

Host file tools slip past the guard in a linked worktree whose records git ignores: it does not judge a record written that way, so the file lands and no commit can ever bring it back. abcd turns such a write down there only when one of its own verbs makes it (iss-2612232149566399, step 1).
