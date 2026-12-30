---
id: dcn-2612300323471291
slug: itd-148-s-block-is-delivered-whole-in
date: 2026-12-30
door: two-way
risk: low
reverse: "Put back the two narrowing conditions (two live sessions in the checkout, or a worktree session's folder jumped back, with a record of where each actor works) in mainCheckoutSignal and MainCheckouts.FileWrite in internal/core/guard/maincheckout.go, or remove both calls in internal/surface/cli, and the matching paragraphs of commands/guard.md and .abcd/rules.json."
files: ["internal/core/guard/maincheckout.go", "internal/surface/cli/guard.go", "internal/surface/cli/hook_occupancy.go"]
rule_texts: ["commands/guard.md", ".abcd/rules.json"]
rule_texts_edited: true
on_auto: true
---
2026-12-30 — itd-148's block is delivered whole in the shell and in the host's file tools: in the main checkout of a repository abcd manages, every agent and sub-agent is refused a write to a tracked file and a git command that moves history or the branch, whoever else is working there (main-checkout). It replaces the narrow first landing, which judged only a checkout two live sessions share or a shell folder that had jumped back: under it one agent alone, and the sub-agents of one session, changed a main checkout unrefused, which criterion 1 and dcn-2612261011397613 do not allow and which iss-213 reports. The count of sessions is no longer read for this rule, and the record of the worktree each actor last worked in is removed. Only a person passes, in their own terminal, and there is no switch. Left alone: reading, fetch, a fast-forward of the default branch from its own upstream, git worktree and abcd's own verbs, staging, push, tags, untracked and ignored paths, the local tier, a command aimed at another tree, a target the guard cannot tell, a repository with no commit or no .abcd/, a linked worktree and a lab's snapshot. A clone of a managed repository is a main checkout of one, as the record writers already judge it. The file tools' half is built at the same place with the same exceptions; the planning interviewer keeps its one record. An agent's work already in a main checkout moves to a worktree by a merge, a stash apply and a copy, none of them refused.
