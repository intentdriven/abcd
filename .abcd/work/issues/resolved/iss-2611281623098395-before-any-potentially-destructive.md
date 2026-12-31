---
schema_version: 1
id: "iss-2611281623098395"
slug: "before-any-potentially-destructive"
severity: "major"
category: "process"
source: "user-observation"
found_during: "the person's ruling during the 2026-11-28 away run"
origin: researcher-authored
production_mode: hand-written
remedy: "Give every abcd verb that deletes, overwrites or moves a record, branch or file and has no preview today a --dry-run that prints exactly what the real run would do and changes nothing: history discard, capture resolve, capture wontfix and spec close, plus the drive's own land step that removes a worktree; keep the preview the report-only forms of sweep, capture migrate, reserve --sweep and ahoy worktree prune --dry-run already give; and make each real run refuse unless a dry-run of the same command over the same state ran within a bounded time, through a receipt abcd writes in the local tier keyed on the command and the tree (or, for a verb that acts on no checkout, such as history discard --root-sha or --pending, in abcd's home keyed on what it acts on), naming the dry-run in the refusal. The guard's existing delete-proof block on git worktree remove, git branch -D and git push --delete (internal/core/guard/deletes.go) stays as it is; the one shell gap is rm -r of tracked paths, which gets the same proof. Grounds: the plan-then-apply pattern of terraform plan/apply and kubectl --dry-run=server, where the apply is checked against the plan it follows."
deferred_after: v0.17.1
deferral_reason: "Steps 1 to 3 shipped in this cycle. capture resolve, capture wontfix, spec close, history discard and embargo triage take --dry-run, and each real run stands on a fresh dry run of the same call (dcn-2611291442558200). capture migrate --apply, sweep --apply, ahoy worktree prune and reserve --sweep --apply stand on their report-only runs (dcn-2611300259057535). The drive draws and re-checks its own dry run before it removes a lane's worktree (dcn-2611300956421399), and the shell guard refuses an unproven recursive rm of tracked paths (dcn-2611300957040798). Two acts remain ungated: the drive's own intent close and issue resolve inside its landing step, and the audit ledger's resolve and wontfix when a verdict is ingested, through abcd intent audit ingest or a spec close's routed review. Neither is a command of its own whose preview a person reads before it runs: the first is a step of an unattended run, and the second's moves depend on a verdict not yet returned. Each needs its own design of what its preview names and who reads it, which cannot be done well before this cut, so they wait for the next cycle."
resolution: "Every act the remedy, the deferral and the later decisions left to this issue now stands on a dry run. The verbs a person types refuse without one of the same call. abcd draws its own before a landing closes a spec or resolves an issue, before a verdict ingest resolves or declines one, and before it removes a lane's worktree or, in the sweep it runs on its own, a finished one. The shell guard refuses an unproven recursive delete of tracked paths. The preflight's throwaway checkout stands on none: abcd makes it for that moment and removes it again."
impact: fix
resolved_by:
  commit: "a4b4fa2cda2fd04b50a561b515d76004117fdfe2"
---

Before any potentially destructive action, abcd must run that command with --dry-run first, with no exception (the person's rule, 2026-11-28). Today some destructive verbs offer a preview (capture migrate without --apply, sweep without --apply) but nothing requires one to have run, several verbs that delete, overwrite or move records or branches have no dry-run at all, and an agent can go straight to the destructive form.

## Deferral 2026-12-01

Deferred past v0.17.1: Steps 1 to 3 shipped in this cycle. capture resolve, capture wontfix, spec close, history discard and embargo triage take --dry-run, and each real run stands on a fresh dry run of the same call (dcn-2611291442558200). capture migrate --apply, sweep --apply, ahoy worktree prune and reserve --sweep --apply stand on their report-only runs (dcn-2611300259057535). The drive draws and re-checks its own dry run before it removes a lane's worktree (dcn-2611300956421399), and the shell guard refuses an unproven recursive rm of tracked paths (dcn-2611300957040798). Two acts remain ungated: the drive's own intent close and issue resolve inside its landing step, and the audit ledger's resolve and wontfix when a verdict is ingested, through abcd intent audit ingest or a spec close's routed review. Neither is a command of its own whose preview a person reads before it runs: the first is a step of an unattended run, and the second's moves depend on a verdict not yet returned. Each needs its own design of what its preview names and who reads it, which cannot be done well before this cut, so they wait for the next cycle.

## Grounds

- pursued: we expect no record to be moved by abcd on a plan that had changed under it; a move of the drive's or of an ingest made over a record changed after its dry run would show this wrong
