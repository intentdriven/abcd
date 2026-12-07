---
id: dcn-2612050952353713
slug: the-drivetui-ma-branch-s-17-merge
date: 2026-12-05
---
2026-12-05 — The drivetui-ma branch's 17 merge commits (Merge branch …, Merge origin/main into …) keep the subjects git composed for them and carry no conventional prefix. Grounds: scripts/check-attribution.sh judges a merge's identity and its outbound text but skips the message rules for merges by design (its header comment on the commits mode, and the merge continue in the commits arm), and a merge's subject is composed by git or the forge, not chosen by its author. Reversal: squash-merge the pull request, or rewrite the merges, if a later gate starts linting merge subjects.
