---
schema_version: 1
id: "iss-2612242231209447"
slug: "a-test-that-uses-a-gittest-repository"
severity: "nitpick"
category: "documentation"
source: "agent-observation"
found_during: "a test-first run, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gittest/repo.go"
remedy: "Say in the doc comments of Env, NewRepo, NewRepoFormat, NewRepoAt, OpenRepo, InitBare, InitBareFormat, CloneBare, PushEmptyTreeCommit and Templates.Repo that the test cannot use t.Parallel, except that a subtest may be parallel once its parent has called one of them. Say in the comments of the helpers that set a variable every time (NeutralCaller, SplitIdentity, SlowPipeGit, HoldLane) that the test cannot use t.Parallel, with no such exception, as the comment of ShimGit does."
---

A test that uses a gittest repository helper and calls `t.Parallel()` panics, and the comment on the helper does not say so. `gittest.Env` sets variables with `t.Setenv` on its first call in a test, and Go refuses `t.Parallel` together with `t.Setenv` in either order. `NewRepo`, `NewRepoFormat`, `NewRepoAt`, `OpenRepo`, `InitBare`, `InitBareFormat`, `CloneBare`, `PushEmptyTreeCommit` and `Templates.Repo` all call `Env`. It sets nothing only when `ABCD_GITTEST_ISOLATED` is already 1, as in a subtest of a test that has called one of them. On 24 December 2026 a test meant to fail first failed for this reason instead, and the run had to be queued again. Read in `internal/gittest/gittest.go`, `internal/gittest/repo.go` and the Go testing package; the comments of `ShimGit` and `RecordGit` already say it.
