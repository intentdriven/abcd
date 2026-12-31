---
schema_version: 1
id: "iss-2612251753359421"
slug: "the-person-s-queue-fills-with-no-warning"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-third round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/record.go"
remedy: "From three quarters of the budget, have `abcd mode queue` say how full the list is and how many open steps only the person can settle, both when a step is added and in the bare listing. Test, failing first: a step that takes the list past three quarters is answered with the fill, and one that leaves it below is not."
---

The list of steps that wait for the person fills up without a word and then refuses the next step.

`abcd mode queue` keeps the open steps within 24 KiB and refuses a step that would pass that (`queueBudget` in `internal/core/autonomy/record.go`). Nothing before the refusal says how full the list is. On 25 December 2026 one account met it with 55 open steps, none with a class of act, which no session could settle, so further steps were kept in a file by hand (reported). A step queued by an older abcd is the person's to settle. Any project whose person is away for long has the same.

## Carried steps count against the same limit, added 31 December 2026

Setting the mode again carries over the queued steps of an earlier record that the person has not yet read (`begin` in `internal/core/autonomy/record.go`), and they count against the same 24 KiB. A new record can therefore start at or near the limit and refuse its first new step. The warning asked for above would also need to reach whoever sets the mode, saying how much of the list is carried. Read in the code; no test was run.
