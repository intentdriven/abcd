---
id: spc-2609211924346308
slug: loop-toward-acceptance
intent: itd-50
origin: researcher-authored
production_mode: hand-written
---
# loop-toward-acceptance

## Summary

The design record for itd-50 as re-scoped on 2026-09-21: the audit-driven
fix round as the last stage of `abcd build`, bounded by the pace rule,
ending an unachievable lane. Narrowed on 2026-12-09 (dcn-2612090409472166): the hand-back to
drafts and the hand verification moved to the draft itd-2612090409554137, and this spec
delivers itd-50's three remaining criteria.

## Scope

1. **The stage** in the implement loop's state file: after `intent audit
   ingest`, a not-met criterion sets the lane to `fix-round` with the
   criteria named; the loop renders the fix brief from them and starts a
   fresh implementer through the same runner path as any lane agent
   (criterion 1).
2. **The bound**: the pace configuration's fix-round count (itd-2609201925079472)
   read per lane; the state file counts rounds; exhaustion, or an auditor
   verdict of unmeetable-as-written, sets `unachievable` (criterion 2).
3. **Inconclusive**: no fix round, no count, one line in the summary
   (criterion 3, first written as 5).

## Out of scope

- A per-intent `audit_mode`; the loop applies to every lane.
- A verification receipt schema; the grounds entry is the record.
- The hand-back to drafts with `replan_reason`, and the hand verification
  at the landing (criteria 3 and 4 as first written): moved to itd-2612090409554137 (dcn-2612090409472166).

## Footprint

- packages: internal/core/implement/loop, internal/core/intent, internal/surface/cli, commands/build.md, commands/implement.md, agents/intent-auditor.md, .abcd/development/brief/04-surfaces/34-build.md
- tests: internal/core/implement/loop, internal/core/intent

## Approach

Two additions to the implement spec's state machine (`fix-round` and
`unachievable`), and the fix brief renderer beside the lane brief renderer.
The auditor's request gains an "unmeetable as written" judgement the ingest
validates, delivered as a reason on a NOT_MET criterion. The `verify` step and
the hand-back write in `internal/core/intent` went with criteria 3 and 4 to
itd-2612090409554137.

## How the criteria are satisfied

| Criterion | Where |
| --- | --- |
| 1 fix round after not-met, re-audit | scope 1 |
| 2 bounded; unachievable | scope 2 |
| 3 (first written as 5) inconclusive counts for nothing | scope 3 |

Criteria 3 and 4 as first written (reopened to drafts with the reason; hand
verification as a grounds entry) moved to itd-2612090409554137 (dcn-2612090409472166).

## Progress

Every criterion this spec now carries has landed. The spec closes, and
itd-50 ships, when lane-1 of run-2612090107083784 lands.

- **Landed: criterion 1.** The validate stage of `abcd build`
  (`internal/core/implement/loop/validate.go`, spc-2609202134338445 piece 8)
  hands a round that did not pass to a fresh implementer briefed on the
  findings, and the next round re-runs every validator, the audit included.
  Under ruling DQ1a (decision 5) an undecided criterion fails the round as a
  not-met one does, and the fix brief names it as undecided.
- **Landed: criterion 2.** The bound: the run's fix-round cap
  (`--fix-rounds`, `pace.fix_rounds`, bundled 5 since the product thinker's
  ruling of 2 December 2026, iss-2612021201375528, first 3 by decision 6) is resolved with
  the pace and kept in the run's state, and a round that does not pass once
  the lane has taken the cap stops the lane at the `handed-back` stage with the
  verdict unachievable and the last round's findings; the run starts nothing
  further for it (`internal/core/implement/loop/handback.go`). The auditor's
  "unmeetable as written" judgement is the `unmeetable` reason on a NOT_MET
  criterion, which the ingest refuses on any other verdict and refuses blank
  (`internal/core/intent/audit.go`); an `intent audit ingest` after the merge
  keeps it in the audit notes, and a build keeps it in the run's `hand_back`
  and record alone, since the loop ingests only a passing round's audit; it is a
  reason, not a fifth acceptance verdict, so the per-criterion vocabulary stays
  as the grill left it. A round whose audit states one hands the lane back
  unachievable at once, whatever fix rounds the cap leaves, naming each such
  criterion and its reason (`internal/core/implement/loop/validate.go`).
- **Moved: criteria 3 and 4 as first written** (the hand-back to drafts
  with `replan_reason`, and the hand verification) went to itd-2612090409554137 (dcn-2612090409472166) after
  the intent auditor judged both not met in two rounds of this lane. The
  first waits on a records-only landing for a handed-back lane, the second on
  a loop step that waits on the person's answer; neither exists. Until then a
  handed-back lane leaves its intent in `planned/`.
- **Landed: criterion 3 (first written as 5).** An audit return the loop reads but cannot take as a
  verdict its request issued is refused, records no verdict, starts no fix
  round and counts against nothing. Handed in finished, by `implement receipt`
  or by a drive's runner, it writes one line in the run's record at the
  `audit-inconclusive` stage, naming the lane, the round and the return's path
  and sha256 with at most 200 bytes of the reason, once per lane and round
  whatever return is handed in, and `implement record` renders it
  (`internal/core/implement/loop/validate.go`, `noteInconclusive`; decision
  dcn-2611281151468718). A return the loop takes up itself writes no line,
  since its agent may still be writing it: a step's standing read, and the
  collection a stop or a take-over makes (`collectArrived`). Neither does a
  return refused at the read (past the 256 KiB cap, or not a regular file),
  which is named in its refusal alone. The brief chapter
  (`04-surfaces/34-build.md`) says the same.
