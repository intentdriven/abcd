---
schema_version: 1
id: "iss-2610230826159867"
slug: "a-resolved-by-stamp-goes-stale-when-its"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "lane C, 2026-10-22/23 crash recovery and stacked builds"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture"
remedy: "Choose between following a rewritten commit by patch-id (a capture restamp verb, or a check in RS003 that offers the patch-id match) and stamping the merged sha at land time; until chosen, RS003's refusal should name the patch-id match it can find, so the fix is one edit"
decision_needed: "Should a stale resolved_by stamp be repaired by following the rewritten commit by patch-id (a capture restamp verb, or an RS003 check that offers the match) or by having the land step write the merged sha, given that either changes what the RS003 ledger gate accepts or who may write the stamp, and that even the interim step changes the refusal message a user reads?"
---

A resolved issue's resolved_by.commit goes stale when the commit it names is rewritten before it reaches the default branch, and nothing follows it. On 2026-10-22/23 lane C re-stamped records by hand three times: twice after rebasing a stacked branch onto a moved parent, and once after re-wording an unpushed commit to drop a scoped prefix. Each time RS003 found the stamp unreachable and the ledger gate failed until the sha was edited by hand. Two designs are open and not chosen here. A lookup by patch-id follows a reworded or rebased unpushed commit to its new sha, but does not survive a squash merge, which already rewrites the cited commit out of existence and which RS003 reports. Stamping at land time instead (resolve names the change, the land step writes the merged sha) survives a squash but needs the land step to own the stamp.

## Evidence 2026-10-27 (lane D, crash salvage)

Rebasing four of the crashed machine's unpushed fix branches onto a default branch that had moved four days left every one of their resolved_by stamps unreachable: those for iss-2610230814127624, iss-2610230016561927, iss-2610230016544142 (then on its pull request alone) and iss-2610230016523625, all four of which are resolved on the default branch now. Each was re-stamped by hand to its commit's new sha before the ledger gate passed, through a fixup commit and an autosquash rebase. In every case the rewritten commit was the same patch, so a patch-id lookup would have found each one.

## Figures 2026-12-23, fourth round

On 23 December `resolved_by` stamps were corrected by hand after each rebase or amend, and commits were retitled by script.
