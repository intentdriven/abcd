---
schema_version: 1
id: "iss-2612240244537209"
slug: "an-approved-branch-waits-for-a-release"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, seventh round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Add one command that puts an approved branch on named commits ahead of the default branch, says whether its own change and its records stayed the same, and offers it for an empty place at the full-run gate. A test puts a branch on two named commits and reads that its own change is the same, and does it again with a commit that alters the change and reads that it is not."
---

An approved branch waits for a release although its full run could go before it, and a branch prepared on commits that are not on the default branch yet is joined and proved by hand. On 24 December 2026 approved, unchanged branches waited for the release before their full runs were queued, until two runs were moved forward by hand (about two hours each, estimate). A branch that had to be ready before the release's two last commits landed was merged with both by hand and then shown to hold the same change: `git merge-tree`, two merges, `git patch-id --stable` and the list of files before and after, and a script comparing every record of the merge with each side, about 10 minutes, twice (estimate). `abcd land` pushes a branch whose full run has passed; no verb puts a branch on named commits ahead of the default branch. Any project with a queue before its default branch has the same.
