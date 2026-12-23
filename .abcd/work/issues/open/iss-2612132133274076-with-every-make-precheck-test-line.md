---
schema_version: 1
id: "iss-2612132133274076"
slug: "with-every-make-precheck-test-line"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "Let one precheck sequence hold more than one narrow slot at once when the machine has room, sized at each admission from the load the gate already reads and the cost of earlier runs (the weighted slot pool the auto-pacing reframing names, with iss-2610161756384596 and itd-2610170634394993), never exceeding the person's ceiling and still yielding to an overdue whole run; measure a precheck on a quiet machine and under a preflight, and hold it to a stated target (for example under 15 minutes at load below the core count)."
deferred_after: v0.19.0
deferral_reason: "dcn-2612141117587547: the fix is the weighted slot pool the auto-pacing ideate reframing names, and graduating that reframing to an intent is the person's act; meanwhile a precheck that empties the test cache took about 28 minutes on 14 Dec (29 gated runs at load 6 to 15) and a mostly cached rerun about 14, against 51 at a mean load near 16 on 13 Dec, and no gate is skipped."
---

With every make precheck test line routed through the load gate (iss-2612131723222298, branch precheckgate-1213), one precheck takes about 51 minutes: on 13 Dec at head 2bfae31be0 it made 30 gated narrow runs covering 81 packages, at load 10 to 28 on 16 cores (mean about 16), against 4 to 6 minutes when its lines ran ungated. The package test time summed to about 1389 s; the rest is each narrow run being capped to two cores and three packages and admitted one after another, one five-minute stand-aside, and the static gates. A machine with half its cores idle still runs a precheck serially, so every builder that runs precheck before a preflight waits far longer than the load needs.

## Deferral 2026-12-14

Deferred past v0.19.0: dcn-2612141117587547: the fix is the weighted slot pool the auto-pacing ideate reframing names, and graduating that reframing to an intent is the person's act; meanwhile a precheck that empties the test cache took about 28 minutes on 14 Dec (29 gated runs at load 6 to 15) and a mostly cached rerun about 14, against 51 at a mean load near 16 on 13 Dec, and no gate is skipped.

## Note, 23 December 2026: each small run joins the queue at the back

The preflight of a change that touches only records makes the same gated runs as a precheck: two eval runs and then 27 test runs, one after another. On one branch the first four waits, the two eval runs and the first two test runs, were 12, 9, 37 and 34 minutes. When they began, 9, 14, 16 and 22 other runs were running or queued ahead. For about half of the third wait the queue ahead was gone and the computer's load kept the gate shut. The gate orders waiting runs by when each one's process started. Every run of the sequence is a new process, so when it joins it is the youngest and stands behind all the others. The token that the runs share does not change that. It only removes the pause between them and gives them one shared limit on how long they stand aside for whole runs. Letting a sequence keep its first place would hold back everyone else's runs on a busy computer, so it would need a bound. The weighted pool in the remedy remains the better answer.

## Figures 2026-12-23, second round

From the other account: make precheck queues each audit run at the narrow gate separately, 28 runs at about ten minutes each by one builder's report, and 27 audit groups at 11 to 30 minutes each in another session's log. A small lane committed at 09:19 was handed in at 10:55, mostly waiting there, and the run was stopped after 2 audits: about 1.5 hours on one small lane (measured from its commit and hand-in times). The workaround was one narrow run with the audits' combined -run pattern. The report asks for the gate to be taken once for the whole precheck, with the audits run inside that one place.

## Figures 2026-12-23, evening

The audit runs that go beside a full run are meant to warn early, and they queue like everybody's small runs, so the warning comes late. On the other account on 23 December, 9 of 27 audit packages had passed 13 minutes before the full run ended, with single waits at the narrow gate of 24, 19 and 12 minutes (measured); on this account 12 of 27 had passed after more than two hours. Asked for: the small checks of one full run take one turn together, or stand before the small runs of others.
