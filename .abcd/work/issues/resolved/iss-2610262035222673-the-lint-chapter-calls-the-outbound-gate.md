---
schema_version: 1
id: "iss-2610262035222673"
slug: "the-lint-chapter-calls-the-outbound-gate"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 567 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/16-lint.md:91"
remedy: "In 16-lint.md:85-92 count five surfaces, not four, and drop 'it is the only one that judges text BEFORE it is public': the guard's forge-text-outbound check (17-guard.md:102, switched on by outbound.forge) judges a posting gh pr or gh issue command's text before it is posted."
finding_ref: cfk-32d25be7f7be7a6c
resolution: "The lint chapter no longer counts four surfaces or calls the verb the only pre-publication check: it names the shell guard's forge-text-outbound rule and abcd's other writers of public text that run scanner.CheckOutbound before they publish. Fixed on the v0.18.1 release branch, where the release cross-check raised the same claim."
impact: internal
---

The lint chapter calls the outbound gate the only surface that judges harness-leak text before it is public, but the guard enforces a forge-text check on gh pr and gh issue text before it is posted

A premise contradiction (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/16-lint.md:91` — "This is the fourth, and it is the only one that judges text BEFORE it is"
- End B: `.abcd/development/brief/04-surfaces/17-guard.md:102` — "(a posting `gh pr` or `gh issue` command whose title or body carries a live"

16-lint counts four surfaces that judge the session-URL and tool-footer class and calls `abcd lint outbound` the fourth and the only one that judges text before it is public. 17-guard enforces `forge-text-outbound`, which refuses a posting gh pr or gh issue command whose title or body carries a live agent-session URL or a tool attribution footer. That check also judges the class before the text is public, so the count and the 'only one' claim cannot both hold.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 567.
