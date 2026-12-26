---
id: dcn-2612250737235318
slug: with-a-git-older-than-2-40-nothing-is
date: 2026-12-25
door: two-way
risk: low
reverse: "Drop the replay in internal/core/ahoy/worktree/patches.go, or add a comparison for git older than 2.40 beside it."
files: ["internal/core/ahoy/worktree/patches.go"]
on_auto: true
---

2026-12-25 — With a git older than 2.40, nothing is judged merged by what it contains. The reason is the second of two steps. A matching patch id only nominates a commit, and abcd then replays the change on that commit's parent, naming the merge base to git merge-tree, which git has accepted since 2.40. The replay runs in an empty repository that abcd makes for it and that borrows the judged repository's objects. So nothing is stored in the judged repository, by a dry run or any other, and its settings and attribute files play no part. The price is that a landing which needed a merge driver, union for one, is not seen by content either. Where content cannot answer, ancestry and the forge's record still do. The result errs towards keeping: a worktree or branch merged by squash or rebase stays for the person to clear, and a review sheet does not join a lane merged by rebase.

The stop check has a step of its own before any of this. It merges the branch into the default branch. A clean merge decides by itself: no change means landed, a change means not landed. Only a conflict or a failure sends it on to the replay, and there an older git leaves it unable to say.

Whatever the git, content says yes only when none of the history is missing (the repository is not shallow), the two branches share a single best common ancestor, and the commit found is not one the branch itself holds. A squash's commit meets one test more: from each earlier state of the branch in turn, it already holds the net change from that state to the tip. So it need not have had what the branch added and itself took back again. Otherwise the branch is not shown merged, and stays. None of this governs the first step of the stop check.

The grounds: equal patch ids do not prove equal changes, and a second comparison written for older gits would be one more place where the only copy of some work could be taken for merged.

The cost is capped where the shell guard waits. Its one judgement allows 256 merges, counting each replay and each state a squashed branch is tested from, and past them takes nothing more for merged. In every judgement one change is tried against at most 8 commits of its patch id. The guard's judgement has 10 seconds, or what remains of the delete proof's 30 seconds if that is less. A worktree listing or prune has 10 minutes, and so has the prune a sweep runs before it removes a worktree. When abcd starts a sweep by itself, its two-minute bound covers both the judging for the listing and the second look at a branch just before it is deleted on origin. A sweep that a person starts has no such bound, and they can interrupt it. Running out of time means not merged, or not judged.

To reverse it, compare the change itself where no replay exists, or remove the replay; the limits are set in the merged judgement's patches file.
