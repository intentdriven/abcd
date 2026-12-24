---
id: adr-2612181424594452
slug: only-abcd-s-review-roles-issue-the
status: proposed
date: 2026-12-18
supersedes: null
superseded_by: null
related_intents: [itd-2612181424589163, itd-22, itd-2610240922461281]
related_rfcs: []
related_adrs: [adr-25, adr-2612100728170293]
---

# ADR-2612181424594452: Only abcd's review roles issue the verdict the landing gates read

## Context

Coding hosts now ship their own reviewers: Claude Code a code-review skill that runs headless, Codex a `codex review` command, OpenCode a built-in review command, Gemini CLI an official extension; Antigravity ships none (checked 2026-12-18, dcn-2612181423596016). An idea to make the host's reviewer abcd's default was reframed by two independent reviewers, who found it fatal as posed: a host reviewer returns findings, not abcd's verdict contract; the bar would differ by host, against harness portability (itd-22); the host picks its own model, against the rule that reviews run on the two strongest classes (dcn-2612131637299397); and a vendor-owned prompt moves with each host release and is outside abcd's attacker-reading audit (itd-151). Already locked: host delegation (adr-25) and roles that name a need, never a supplier (adr-2612100728170293).

## Decision

We will let only abcd's review roles issue the verdict the landing gates read. A host's built-in reviewer or agent supplies findings to a role, handed to it as untrusted data and verified by it before they count, and never bears the verdict itself. The person's own layer may name a host agent as a role's whole supplier only on a host where it has passed the role's seeded-defect conformance set and its model and level are recorded in the class the role requires. A billed review tier is never a default. Roles with no verdict contract (explore, plan) are outside this rule and may take a host agent by default. Accept it with `abcd decide accept adr-2612181424594452` once it is in force.

## Alternatives Considered

- **The host's reviewer as the default verdict-bearing reviewer, abcd's as an optional second.** Rejected: the four fatal findings in the context.
- **Ignore host reviewers; abcd's reviewers alone.** Rejected: the labs' reviewers improve as products, and leaving them out makes abcd's review weaker than the host's free default.
- **Host findings as evidence to abcd's roles, a host supplier only on evidence (chosen).** Keeps one gate on every host and takes the labs' gains as input.

## Consequences

Easier: abcd's review gains from every host reviewer release without a change to its gate. Harder: each host needs a runner for its reviewer and a parser for its findings, whose format can change without notice (Codex's is undocumented), and a seeded-defect conformance set per role must exist before any host supplies a whole role. New obligations: receipts record each finding's source and the model and level it ran at; host output enters a reviewer prompt only as data; a brief invariant states the rule when the intent is built (itd-2612181424589163).
