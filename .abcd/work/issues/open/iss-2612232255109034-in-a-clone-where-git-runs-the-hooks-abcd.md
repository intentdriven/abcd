---
schema_version: 1
id: "iss-2612232255109034"
slug: "in-a-clone-where-git-runs-the-hooks-abcd"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/defaults/pre-commit"
remedy: "Strip control bytes and compare without regard to case with bash's own means, set only around those comparisons. Read all contents through one `git cat-file --batch`, and refuse if fewer come back than were asked for. A trial took 1.1 to 1.3 seconds for 300 files and gave the same answer in 13 cases. Add the digest of today's template to `staleGuardHookHashes`, so that repositories already set up get the new hook. Change both copies. Test: 3 and 30 files start equally many programs, and every refusal holds."
---

In a clone where git runs the hooks abcd commits, `.githooks/pre-commit` starts nine programs for every staged file: seven `tr`, one `git show` and one `cat` (`internal/core/ahoy/defaults/pre-commit`, the loop at line 886 and the functions at 324 and 355). `pre-merge-commit` runs the same script, and in a merge every file coming in counts. The loop runs in full when the private list is absent or empty, just after the hook has said that nothing is checked, and it prints nothing while it works. Measured twice on a busy 16-core Mac (load 15 to 23): 100 files 3.5 and 4.1 seconds, 300 files 12.2 and 12.9, a merge of 300 files 12.7 and 13.2; with `--no-verify` 300 files took 0.05. By calculation 1,000 files need about 30 seconds of processor time. abcd's own `.githooks/pre-commit` has the same loop. The loop is there since v0.4.2.

Added 24 December 2026: the template released in v0.19.0 and v0.19.1 is not on `staleGuardHookHashes`. Add the digest of every released template that the list lacks, so that a repository set up by any earlier release gets the new hook. Store the old templates as test files: `lastReleasedGuardHook` makes the old one from today's by one replacement, which no longer works once the loop changes.
