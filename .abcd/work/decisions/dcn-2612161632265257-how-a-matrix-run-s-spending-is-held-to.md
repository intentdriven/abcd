---
id: dcn-2612161632265257
slug: how-a-matrix-run-s-spending-is-held-to
date: 2026-12-16
door: two-way
risk: high
reverse: "Return spendBudget in internal/core/matrix/spending.go to holding a copy's declared cost alone, and drop Request.Spend; the spending records an abcd before this did not write are already read as absent."
files: ["internal/core/matrix/spending.go", "internal/core/runner/spend.go"]
on_auto: true
---
2026-12-16 — How a matrix run's spending is held to its cap while its copies run (spc-2612160118357936 step 5), in every launch and not only an experiment's, since a run by hand names a cap too. A harness that reports each step is followed step by step and holds its cell's declared cost. A harness that reports at its end, claude, is handed all that is left of the cap as its own limit and holds all of it, as the spec says, so no other metered copy starts until it ends: one that does not fit waits for it rather than being passed over. A copy that reports by step and spends past its own declared cost into what is held is ended, and the one that holds it is not, since it is inside its own limit; every metered copy is ended once what was really spent reaches the cap. A copy cut off counts at its declared cost at least, because the step it was in is reported by nobody, and a zero cost from a claude session that failed counts as no cost reported, since its documentation says a crashed session's total may be zeroed. Where a cell names no price, which only a run planned by hand can do, work reported at a cost of zero leaves the run's spending unknown, so its copy goes on and no metered copy starts after it, the rule a copy that reports nothing already had. What each copy holds and then what it is counted at are written to the run's records, because neither a trial's cost nor a launch killed outright can say it. The response that crosses a limit is paid for before it is reported, so a run can pass its cap by that much; no headroom is held back, since the spec hands over what is left.
