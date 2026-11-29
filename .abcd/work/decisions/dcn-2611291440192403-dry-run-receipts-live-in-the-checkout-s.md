---
id: dcn-2611291440192403
slug: dry-run-receipts-live-in-the-checkout-s
date: 2026-11-29
---
2026-11-29 — Dry-run receipts live in the checkout's local tier at .abcd/.work.local/dry-runs/, and in abcd's home at ~/.abcd.noindex/dry-runs/ for a verb that acts on no checkout: history discard by --root-sha or --pending, and the embargo triage's wontfix in the private store (iss-2611281623098395 step 1). Grounds: the local tier is per-worktree and gitignored, so a receipt never reaches a commit and a sibling worktree's dry run never admits this one's run; the home directory is created private (0700) through the same scope check every home writer uses. Reverse: change receipt.LocalRelDir and receipt.HomeLeaf.
