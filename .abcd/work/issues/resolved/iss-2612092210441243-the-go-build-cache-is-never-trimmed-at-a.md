---
schema_version: 1
id: "iss-2612092210441243"
slug: "the-go-build-cache-is-never-trimmed-at-a"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_worktree_kick.go"
remedy: "Start the detached trim from a directory of its own that holds no program and is no repository (a state directory under ~/.abcd.noindex), hand it the checkout the lane opened from and pass that checkout as tools.LookPath's existing dir parameter, so a go inside the lane's checkout is still refused while tools.LookPath and its guard rule stay untouched for every other caller; add a test with go installed under HOME and the trim started as the lane kick starts it, watched fail first, and a test that puts go inside the lane's checkout, starts the trim the same way, and sees it refused."
resolution: "A lane's detached trim now runs from its own empty directory in the abcd home and holds its go outside the lane's checkout and worktree, each named to the in-checkout rule, and starts none when the lane names no absolute checkout (dcn-2612092256579582)"
impact: fix
---

The Go build cache is never trimmed at a lane's start on an account whose go lives under its home. kickCacheTrim spawns `abcd ahoy worktree trim-cache` with its working directory set to the home (spawnCacheTrim, internal/surface/cli/ahoy_worktree_kick.go:89-90), and goCachePath resolves go through tools.LookPath("go", "") (internal/core/ahoy/worktree/cachetrim.go:203), whose guard list takes the working directory as a tree no program may come from (internal/core/tools/local.go:242-249). GuardForms leaves the account's home out only for the working trees around a guard, never for the guard itself (internal/core/tools/install.go:797-806), so any go under the home is refused: here PATH finds ~/.local/go/bin/go (the go.dev tarball, put on PATH by the shell profile), nothing under the checkout. Since 7fdb12f13 (2026-11-21), which introduced the lookup and its skip, the code entails that every trim started from the home records the skip in ~/.abcd.noindex/go-cache-trim.json and deletes nothing; that file keeps only the last run, which on 2026-12-09T21:51:34Z recorded the skip; the cache at ~/Library/Caches/go-build stands at 132 GiB against the 100 GiB default limit, with 107 GiB free on the volume, and grows with every lane of a week-long drive. Of the trims that start themselves, only the load gate's at the disk floor still runs (it resolves go from a checkout), and only once the floor bites; `abcd ahoy worktree prune` trims after reclaiming a worktree (internal/surface/cli/ahoy_worktree.go:277, 309-310), and a hand-run `abcd ahoy worktree trim-cache` from a checkout succeeds, which is the workaround until the fix. The same refusal waits for every person who installs Go under the home (~/.local/go, ~/go, ~/sdk, goenv, asdf, mise).
