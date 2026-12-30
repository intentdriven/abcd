---
id: dcn-2612300022490613
slug: itd-148-landing-1-how-the-main-checkout
date: 2026-12-30
door: two-way
risk: low
reverse: "Change or remove internal/core/guard/maincheckout.go and its ProtectingMainCheckouts call in internal/surface/cli/guard.go, and the paragraph in commands/guard.md."
files: ["internal/core/guard/maincheckout.go", "internal/surface/cli/guard.go", "commands/guard.md"]
rule_texts: none
on_auto: true
---
2026-12-30 — itd-148 landing 1: how the main-checkout block tells an agent from a person, and what it judges. A person is let through because the guard hook runs only for an agent's commands, so there is no switch to set and none an agent could write. A repository counts as managed where its main checkout holds .abcd/, the test the other hooks use. Left alone beside the listed cases: staging, push, tags, new and deleted branches, a fast-forward-only merge or rebase onto the default branch's own upstream, a repository with no commit yet (no worktree can be made there) and a lab's snapshot. A line whose folder or target the guard cannot fix is not refused. Grounds: a wrong refusal of everyday work counts as heavily as a missed write, and the guard is a mistake filter (adr-42).
