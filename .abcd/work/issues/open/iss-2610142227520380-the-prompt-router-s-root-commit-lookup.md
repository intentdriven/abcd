---
schema_version: 1
id: "iss-2610142227520380"
slug: "the-prompt-router-s-root-commit-lookup"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "spc-2610111627213138 security round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/rules_prompt.go"
remedy: "Cache the root commit per checkout (it never changes), or read it from the commit-graph, so the 2 s cap is never reached after the first lookup."
---

The prompt router's root-commit lookup (boundedRootCommit) is a full-history rev-list under a 2 s cap. On a very large repository without a commit-graph it could exceed that cap on every prompt, so the live drain and the tied-note recall would skip every prompt, each with a stderr line, and staged transcripts would never drain there. It measured 0.01 s on this repository (7,873 commits), so the failure is projected, not observed.

Added 23 December 2026: the status line runs the same walk, when a history index exists and neither CLAUDE.md nor AGENTS.md carries abcd's block, under 300 ms for its git work. When that runs out, the line stays empty, the person's earlier status command included, at every refresh until git writes a commit-graph, because nothing is kept. Measured without one: 0.10 to 0.12 s for 18,872 commits, so the limit is projected near 55,000. Smaller repair, for unregistered repositories only: ask git, without fetching, if any registered root commit exists there; if none does, skip the walk. `TestStatuslineKillsTheRootCommitGit` chooses a blank line on a hung git, not a lasting one.

Added 23 December 2026: now seen, on an invented repository of 500,000 commits without a commit-graph: five walks at a session's start, one at a prompt, two at a stop, two at a sub-agent's stop (git's own log, checked by two reviews). The prompt's status block is lost. Repair: run the walk beside the status read, not before it. The person's cure: `git commit-graph write --reachable`.
