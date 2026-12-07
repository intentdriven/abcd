---
id: dcn-2612041820498510
slug: the-cli-output-redesign-is-built-on-one
date: 2026-12-04
---
2026-12-04 — The CLI output redesign is built on one long-lived branch, cliout-1204, with each group of commands on a worktree branch merged back into it, golden tests per command run narrowly through the load gate, then one review pair, one preflight and one pull request for the whole. Grounds: the person asked to save preflight and CI by building the change as a whole and moving it to main once it works; one preflight over the merged branch tests the redesign as it lands. Reverse by landing groups separately if the branch grows past what one review can read.
