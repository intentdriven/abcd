---
schema_version: 1
id: "iss-2612251829006106"
slug: "the-texts-of-the-squash-rule-name-only"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/deleteproof.go"
remedy: "Confirm the merged-in case with a test of Merged, then say in each text that whatever the tip no longer has and the squash commit never had can go with the branch, work merged in from another branch included, and which states are asked from; where the decision record needs the same, write a new decision and leave the old one as it stands."
resolution: "The ahoy and guard pages, the two brief pages and the comments on the rule now say which states a squash is tested from, that what the branch added and took back, and work merged in from another branch and not kept, can go with the branch, and that a change taken back on lines the default branch has since changed keeps it instead. A test of Merged pins each case, and a new decision completes the earlier one."
impact: fix
---

The texts of the squash rule name only what a branch added and itself took back as able to go with a deleted branch, and more can go. Say branch b merges branch g and keeps only its own side, g is then deleted with the safe delete of git, which allows it because b holds every commit of g, and b lands on the default branch as one squash commit. By the code, the squash commit holds the net change from each earlier state to the tip of b, since neither has the work of g, so b is judged merged and may be deleted, and the work of g goes with it. The command pages on ahoy and guard, the brief pages on both and the comment at the head of internal/core/sweep/deleteproof.go do not say so. The same texts, and the decision record on the merged judgement, speak of the earlier states of the branch, while since in internal/core/ahoy/worktree/patches.go also asks from commits of the default branch that the branch merged or began at. This holds once the change that judges a squash by replaying it is on main. The rule itself is not in question, only what the texts say. Found by reading on 25 December 2026; neither case has been run.
