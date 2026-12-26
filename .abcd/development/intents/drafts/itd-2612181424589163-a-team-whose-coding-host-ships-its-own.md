---
id: itd-2612181424589163
slug: a-team-whose-coding-host-ships-its-own
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612100728152309]
related_adrs: [adr-2611011231015519]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A team whose coding host ships its own reviewer gets its findings in abcd's review

## Press Release

> **A team whose coding host ships its own code reviewer gets that reviewer's findings in every abcd review, and abcd's review roles still alone decide what lands.** Where the host offers a reviewer (Claude Code's code review, Codex's `codex review`, OpenCode's review command), abcd runs it on the change at a level that spends nothing beyond the session's plan and hands its findings to abcd's own reviewer as evidence to check. As the labs improve their reviewers, abcd's reviews find more, with the same gate on every host. The roles that gate nothing, exploring a codebase and drafting a plan, use the host's own agents where it has them, with abcd's as the fallback. Reframed from the ideate verdict dcn-2612181423596016.

## Why This Matters

The labs invest in their reviewers as products, and four of the five hosts checked on 2026-12-18 ship or publish one; a small project's reviewer prompts fall behind that supply, and ignoring it leaves abcd's review weaker than the host's free default. Handing the host the verdict instead would make the bar differ by host, move with every host release, and escape the model-class rule (dcn-2612131637299397), so the gain is taken as evidence, not as the gate (adr-2612181424594452).

## Mechanism

We expect a review that receives a host reviewer's findings to catch more seeded defects than abcd's reviewer alone, because the two read the change under different prompts and orchestration, and reviewers with different prompts find partly different errors; we expect no rise in false blocks, because abcd's reviewer verifies each host finding before it counts.

## Scope Conditions

- Hosts whose reviewer runs headless and returns findings a program can read (Claude Code, Codex, OpenCode as of 2026-12-18); a host with none (Antigravity, Gemini CLI without its extension) runs abcd's reviewer alone, with the same gate.
- The host review runs at a level counted against the session's plan; a billed tier (Claude Code's cloud review) is never a default, and runs only under a budget of the person's own (adr-2611011231015519).
- The roles that gate nothing are those with no verdict contract (explore, plan); every verdict-bearing role keeps abcd's charter.
- The build waited until the Vertex route worked, since it extends the same runner seam. The opencode route to Vertex is held (dcn-2612241135066951), and what this build waits for in its place is the person's to say.

## Acceptance Criteria

- **Given** a host that ships a reviewer, **when** abcd's build loop reviews a change, **then** the host's review runs on the same diff, its findings reach abcd's reviewer marked as untrusted evidence, and the receipt names their source and the model and level they ran at, or marks them unknown.
- **Given** a host with no reviewer, **when** the loop reviews a change, **then** abcd's reviewer runs alone and the verdict contract is byte-for-byte the same shape as on a host with one.
- **Given** a host review that reports findings, **when** abcd's reviewer issues its verdict, **then** the landing gates read only that verdict, never the host's findings directly (adr-2612181424594452).
- **Given** no personal setting, **when** a host review would start at a billed tier, **then** it does not start and the receipt says so.
- **Given** the person's own setting names a billed tier, **when** a host review would start at it, **then** it starts only under a budget of the person's own, as adr-2611011231015519 requires of every route billed per use: its ceiling is reserved against what is left before it starts, a start whose ceiling does not fit is refused, and a start with no budget set is refused, naming the setting; the receipt says which.
- **Given** the person's own layer names a host reviewer as a role's whole supplier, **when** that host has not passed the seeded-defect conformance set for the role, or its model cannot be recorded in the required class, **then** the setting is refused naming which.
- **Given** a role with no verdict contract (explore, plan), **when** the host ships an agent for it, **then** the host's agent runs, and abcd's runs when the host has none.
- **Given** the seeded-defect set, **when** it runs with and without the host pass on each host that ships a reviewer, **then** the result records defects found and false blocks for both, the evidence for the mechanism above.

## Open Questions

- Which hosts' agents count as explore and plan suppliers, and whether a host's security review feeds the security role the same way.
- Whether the host pass runs on every review or only above a change size, given its plan cost.
- How the seeded-defect conformance set is built and kept, and who rules a host admitted as a role's supplier.

## Decisions

- dcn-2612181423596016: the ideate verdict, reframed by two independent reviewers, that a host's reviewer supplies findings and never the role.
- The product thinker confirmed the routing on 2026-12-18: this intent, adr-2612181424594452 for the gate rule, and a bound on roles-name-a-need-not-a-vendor; the plumbing goes to the brief when built.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
