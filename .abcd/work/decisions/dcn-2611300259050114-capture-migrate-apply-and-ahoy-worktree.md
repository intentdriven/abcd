---
id: dcn-2611300259050114
slug: capture-migrate-apply-and-ahoy-worktree
date: 2026-11-30
---
2026-11-30 — capture migrate --apply and ahoy worktree prune key their receipt on the checkout's HEAD and on what each would act on (iss-2611281623098395 step 2): migrate on the bytes of every record its report would rewrite, as the step-1 verbs key the files they touch; prune on each worktree it would reclaim, by name, with its branch, place, notes count and the ignored paths that go with it, leaving kept worktrees and the Go cache trim unkeyed. Grounds: a record or a reclaimed set that changes between the dry run and the run means the run would do what nobody read, while a kept worktree is left whatever it holds and the cache is rebuildable output that moves with every build, so keying either would refuse runs for changes they never act on. Both plan through the dry run at the front door and then act, as step 1's verbs do; the real prune's plan skips the cache walk. Reverse: change pruneItems in internal/surface/cli/ahoy_worktree.go or the migrate plan in cli.go.
