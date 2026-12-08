---
id: dcn-2612041849523965
slug: the-sweep-the-shell-guard-s-delete-proof
date: 2026-12-04
---
2026-12-04 — The sweep, the shell guard's delete proof and the reservation sweep's branch deletion treat every branch in abcd's folder (refs/heads/abcd/ and below) and the three old names (abcd-reserved/, abcd-status/, abcd-spotcheck) as never deleted by hand; the reservation sweep alone deletes a spent reservation under either name, through the App. A plain branch named abcd, in any case, is refused where abcd creates or accepts a branch: ahoy worktree add and land. Git keeps refs/heads/abcd and refs/heads/abcd/<x> as a file and a folder of one name, and a case-insensitive filesystem folds ABCD onto it. The pre-push hook keeps the three old receipt-less rows beside the new ones, and the guard registry gains a new-name fixture beside each old one, while a release reads the old names. Grounds: dcn-2612021307051685 asks guard patterns to cover both names during the transition and the folder name refused. Reverse in the later release that drops the old read, by removing the Legacy constants in internal/core/claim/folder.go and every row and fixture naming them.
