---
schema_version: 1
id: "iss-2612230106446889"
slug: "abcd-sweep-can-take-minutes-in-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/merged.go"
remedy: "In ahoy/worktree/merged.go, work out the default branch's patch ids once per run, in memory, as a stream from the oldest merge base among the branches still to judge, and look each branch up. Keep each id with its commit and count a match only when that commit is not already in the branch's own merge base; without that, a change made and reverted before the branch was cut would make the branch look merged, and the sweep would delete it. Read the stream without the 32 MiB limit on one log (once the run's time is read, as below, that bounds it instead, and no log is held whole), and treat a commit with no id and any failed read as not merged. Never keep a merged verdict on disk, and leave the guard's delete proof and the last check before a delete as fresh single judgements. As a first small step, judgeTip can answer not merged at once for an ancestor with no commit of its own. Let judgeAll (list.go beside it) stop when the run's time ends and list the rest as not judged and kept, and show what is being judged. Add a test for the change that was reverted and made again."
resolution: "abcd sweep, and listing and pruning worktrees, now share one reading of the default branch's changes among the branches they judge together, instead of reading them again for every branch never merged, so a repository with many old branches is judged sooner; an automatic sweep whose time runs out while it judges the worktrees removes none of them and says it was stopped. 476cc574b4 holds the shared reading; the check that refuses such a sweep as stopped while judging the worktrees came with b878e1ca01."
impact: fix
resolved_by:
  commit: "476cc574b4"
---

abcd sweep can take minutes in a repository with many old branches that were never merged. For each such branch it compares the branch's changes with everything the default branch gained since the branch was cut, and it starts that comparison again from nothing for the next branch. In abcd's own checkout the branch checks alone took about three minutes on 23 December 2026: one run, 457 branches, load 14 to 18, measured by a script that repeats the checks and does less than the command. The six other repositories on that computer have at most a handful of such branches and would take well under a second. The same work can stop the automatic sweep from removing anything: it has two minutes for everything, and judging the worktrees never looks at the clock. That may be the real cause of the timeouts iss-2611221058573402 puts down to a busy computer. The code is older than the review's range.

Added 23 December 2026: bare `abcd ahoy worktree`, `list` and `prune --dry-run` run the same judgement. One listing took 4 min 52 s (382 linked worktrees, `gh` off the PATH, load 59 falling to 21). The remedy must also serve `rebased()`, whose `git cherry` works through the default branch again for each branch. The run's time limit belongs to the sweep, so say whether the listing gets one. No names-only form is needed: `git worktree list` gives it.

Added 23 December 2026: two costs this remedy leaves. The automatic sweep looks for a process at work in a worktree before it asks whether the worktree is unmerged or outside the store, though such are kept anyway (`judge.row`, sweep.go). It judges a branch fully before asking whether it is a build lane's, the only kind deleted (`sweepBranches`, branches.go; `sweepRemote`, remote.go). Ask the cheap question first in all three places, still probing dirty worktrees. Those looks: about 80 seconds calculated for 385 worktrees. The report must then count branches not judged (dcn-2611161459048806). A person's sweep stays as it is.

Added 23 December 2026: on an invented repository of 60,000 files and 40 worktrees, status reads are the larger part of `abcd ahoy worktree list` (68 s); this remedy leaves about four fifths of that wait. A few worktrees at a time are safe: status reads of 12, four at once, were 1.7 to 2.7 times faster. A drain with nothing to do also waits for this sweep.
