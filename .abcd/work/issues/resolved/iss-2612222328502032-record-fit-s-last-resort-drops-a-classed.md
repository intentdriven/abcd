---
schema_version: 1
id: "iss-2612222328502032"
slug: "record-fit-s-last-resort-drops-a-classed"
severity: "nitpick"
category: "bug"
source: "review-followup"
found_during: "review of queueact-1220 (PR 2203), rounds 3 and 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/record.go"
remedy: "Count a classed settled step that Fit lets go under a counter of its own, printed as classed, and reword the ShedSettled field comment and the comment in Fit so each says such a step is let go only on a record past the file budget; the help and page sentences are iss-2612222328522011's."
resolution: "Fitting a record lets go only stops, items handed back and open steps: settled steps stand in a file of their own, are not counted against the record's budget and are never let go, so no classed settled step is dropped or counted as unclassed."
impact: fix
resolved_by:
  commit: "5c6108deb7"
---

Record.Fit's last resort drops a classed settled step and counts it in ShedSettled, which is printed as settled steps with no act class that were let go; the Record comment says a classed settled step is never let go while the person is away. It is reachable only with a queue past about 62 KiB, which only a hand-edited or pre-budget record has, so the harm is a false label on an unreachable path.
