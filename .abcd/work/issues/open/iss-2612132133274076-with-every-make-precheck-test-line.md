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

## Figures 2026-12-23, second round

From the other account: make precheck queues each audit run at the narrow gate separately, 28 runs at about ten minutes each by one builder's report, and 27 audit groups at 11 to 30 minutes each in another session's log. A small lane committed at 09:19 was handed in at 10:55, mostly waiting there, and the run was stopped after 2 audits: about 1.5 hours on one small lane (measured from its commit and hand-in times). The workaround was one narrow run with the audits' combined -run pattern. The report asks for the gate to be taken once for the whole precheck, with the audits run inside that one place.

## Figures 2026-12-23, evening

The audit runs that go beside a full run are meant to warn early, and they queue like everybody's small runs, so the warning comes late. On the other account on 23 December, 9 of 27 audit packages had passed 13 minutes before the full run ended, with single waits at the narrow gate of 24, 19 and 12 minutes (measured); on this account 12 of 27 had passed after more than two hours. Asked for: the small checks of one full run take one turn together, or stand before the small runs of others.
