---
id: dcn-2612050152078623
slug: abcd-refuses-a-branch-named-abcd-abcd
date: 2026-12-05
---
2026-12-05 — abcd refuses a branch named abcd, abcd/reserve or abcd/status, in any case, at ahoy worktree add and land and in the committed pre-push hook, which refuses any push that writes one and lets one be deleted. Each stands where abcd's folder of branches or one of its families' folders stands, so origin would refuse every reservation, status or spot-check push while it exists. A branch made on the forge directly is outside these checks and is removed by deleting it. This widens dcn-2612041849523965, which named the bare abcd alone. Grounds: the folder is abcd's, so the clash is abcd's to refuse. Reverse with FolderClash in internal/core/claim/folder.go and the abcd case in .githooks/pre-push.
