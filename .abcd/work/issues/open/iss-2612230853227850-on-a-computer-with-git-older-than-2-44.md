---
schema_version: 1
id: "iss-2612230853227850"
slug: "on-a-computer-with-git-older-than-2-44"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/lazyfetch.go"
remedy: "Keep the answer with answerKept under repoKeyOf(root), which hashes the common config and environment and gives no key where that config includes a file. Also hash config.worktree, with no key where it has an include, as trackedKeyOf does. Test: below 2.44, several object reads make one configuration read, and a promisor remote then added to config or config.worktree is refused."
reported_in: ["https://github.com/intentdriven/abcd/issues/2139"]
---

On a computer with git older than 2.44, abcd starts an extra git process before each git command that reads objects and before every ls-files, so commands and hooks are slower there. lazyFetchGuard in lazyfetch.go calls readFloorConfig each time to learn whether the repository is a partial clone. Only git's version is kept for the life of the process; the answer from the configuration is read again. A newer git skips the read. An outside report from git 2.43.0 counted 690 such reads among the 1,405 git processes of one abcd status, and about 2 of its 13 seconds. A run on 23 December confirmed the extra process with git's version set by the test: five object reads started 10 git processes as 2.43.0 and five as 2.52.0. The outside report's counts and times were not repeated here. The read guards against a fetch that runs a program the repository names (iss-2610090821527948), so a reused answer must not miss a changed configuration.

## Note, 25 December 2026

Also reported on 15 December 2026 in https://github.com/intentdriven/abcd/issues/2139. Please credit whoever reported this in the same change that fixes it.
