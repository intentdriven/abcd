---
id: itd-2612041215537886
slug: every-abcd-managed-repository-s-project
spec_id: spc-2612041216447250
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
target_release: next
---

# The project page shows a documented set of figures by default

## Press Release

> Every abcd-managed repository's project page shows, by default, a fixed set of figures that each say what they count and where the evidence comes from: how long a change takes to merge (median and p90), how often the merge queue runs and fails, how many lines the tree holds, and which records mention which, beside the figures it already shows. A figure the repository has no evidence for is left out rather than shown as zero. Agent tokens and launches appear only when the person turns them on for that repository, as totals that say what they cover, never an account, a billing route or money.

## Why This Matters

> A rebuild of the project page on 4 December 2026 had to drop five figures the person wanted, because the build could not find their evidence in the repository. Two of them needed no new data at all, only computing from the tree, and the forge-side ones were already read by abcd's landings verb but kept on one computer. A visitor to a repository's page should see how the work actually moves, and a figure without a stated basis misleads more than it informs.

## Mechanism

> We expect the figures to appear for any managed repository because each is either computed from the git tree at build time or read from evidence files committed beside the records, so the site build keeps reading the repository and nothing else (its no-network invariant). We expect them to stay honest because each figure is defined once in a registry naming its definition, basis, source and reader, aligned where it can be with established delivery and community-health metrics (DORA, CHAOSS), and the dashboard and the landing-cost report read the same registry.

## Scope Conditions

- The site build reads the repository and no network; forge figures exist only once committed as evidence. <!-- cond: cond-2612041216443283 -->
- Forge figures apply to a repository with a declared forge, pull requests and, for queue figures, a merge queue; a repository without them shows those figures as absent. <!-- cond: cond-2612041216448010 -->
- Agent figures come from each computer's own launch ledger and cover only the computers and accounts that published them. <!-- cond: cond-2612041216443764 -->

## Acceptance Criteria

- Given any managed repository, When its project page is built, Then it shows lines of code by week and a mentioned-in-text relation between records, computed from the tree with no collection step.
- Given a repository with a declared forge, When the person or their CI runs the evidence verb (an extension of landings), Then per-landing facts (opened, merged, merge-queue runs and their outcomes) are committed as plain evidence files, and nothing else is written outside the repository's record.
- Given committed landing evidence, When the page is built, Then it shows time to merge as median and p90 per week and the merge-queue failure rate per week, derived from those files alone.
- Given a figure the repository holds no evidence for, When the page is built, Then that figure is left out and the page says which evidence would supply it, never showing zero.
- Given each figure on the page, When a visitor opens its explanation, Then it states the definition, the basis, the source and the commit it was read at, from the registry.
- Given the person has not opted in, When the page is built, Then no agent token or launch figure appears; given they opt in for that repository, Then totals appear with their basis and coverage, and no account, billing route or money.
- Given a new figure is proposed, When it is added, Then it is added as a registry entry naming its evidence and reader, and the dashboard and landing-cost report read the same entry.

## Open Questions

_None recorded yet._

## Decomposition

- Capability (this intent): the default figure set on the project page, its registry, and the committed landing evidence.
- Trust rule (ADR, with the spec): agent figures are published only on the person's per-repository opt-in, never an account, billing route or money.
- Related records: the landing-cost draft itd-2611011325403127 and the dashboard itd-2610032150577708 read the same registry rather than computing their own figures.

The idea came through the admission gauntlet on 4 December 2026 with a reframed verdict; this draft carries the reframing.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
