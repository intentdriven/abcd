---
id: dcn-2612252053469749
slug: a-squash-is-judged-merged-when-its
date: 2026-12-25
door: two-way
risk: low
reverse: "Restore the narrower wording on the ahoy and guard pages and in the two code comments."
files: ["commands/guard.md", "commands/ahoy.md", "internal/core/ahoy/worktree/patches.go", "internal/core/sweep/deleteproof.go"]
on_auto: true
---
2026-12-25 — A squash is judged merged when its commit holds the net change to the tip from each earlier state of the branch: the branch's own commits the default branch lacks, and the default branch's commits it began at or merged. So what the tip no longer has and that commit never had need not be on the default branch, and can go with a deleted branch. dcn-2612250737235318 names one such case, what the branch added and itself took back; work the branch merged from another branch and did not keep, as a merge that kept only its own side leaves it, is another, and the pages now say both. It does not follow for every history: each net change is replayed on that commit all the same, so a change taken back on lines the default branch has since changed its own way conflicts, and the branch is kept although everything it ends with has landed (iss-2612251828580021). The rule itself does not change, and the earlier record stands as written.
