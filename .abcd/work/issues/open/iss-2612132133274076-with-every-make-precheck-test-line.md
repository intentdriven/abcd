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
deferral_reason: "The fix is the weighted slot pool the auto-pacing ideate reframing names, and graduating that reframing to an intent is the person's act; a full precheck on 14 Dec took about 14 minutes for 28 gated runs after the packing in iss-2612131723222298's fix, so the cost is minutes per change rather than the 51 measured on 13 Dec, and no gate is skipped meanwhile."
---

With every make precheck test line routed through the load gate (iss-2612131723222298, branch precheckgate-1213), one precheck takes about 51 minutes: on 13 Dec at head 2bfae31be0 it made 30 gated narrow runs covering 81 packages, at load 10 to 28 on 16 cores (mean about 16), against 4 to 6 minutes when its lines ran ungated. The package test time summed to about 1389 s; the rest is each narrow run being capped to two cores and three packages and admitted one after another, one five-minute stand-aside, and the static gates. A machine with half its cores idle still runs a precheck serially, so every builder that runs precheck before a preflight waits far longer than the load needs.

## Deferral 2026-12-14

Deferred past v0.19.0: The fix is the weighted slot pool the auto-pacing ideate reframing names, and graduating that reframing to an intent is the person's act; a full precheck on 14 Dec took about 14 minutes for 28 gated runs after the packing in iss-2612131723222298's fix, so the cost is minutes per change rather than the 51 measured on 13 Dec, and no gate is skipped meanwhile.
