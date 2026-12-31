---
schema_version: 1
id: "iss-2612301031348430"
slug: "a-throwaway-clone-of-an-abcd-managed"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of the main-checkout refusal (itd-148)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard.go"
remedy: "Leave a repository under a main checkout's own local tier out of the protected main checkouts in guardMainCheckouts, since it is that checkout's throwaway; test a managed clone in the tier with a commit and a branch switch."
---

A throwaway clone of an abcd-managed repository, or a fixture holding .abcd, made under a main checkout's local tier is itself protected as a main checkout once it has a commit: a git command there is refused and the agent is sent to make a worktree of a repository it is about to throw away. Sessions that work on abcd make such clones.
