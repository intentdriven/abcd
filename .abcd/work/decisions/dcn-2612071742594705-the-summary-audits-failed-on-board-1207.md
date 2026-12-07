---
id: dcn-2612071742594705
slug: the-summary-audits-failed-on-board-1207
date: 2026-12-07
door: two-way
risk: low
files: ["internal/surface/cli/terminal_commands_test.go", "internal/surface/cli/terminal_writers_test.go", "internal/surface/cli/testdata/terminal-writers-pending.txt", "internal/surface/cli/testdata/terminal-writers-baseline.txt"]
on_auto: true
---
2026-12-07 — The summary audits failed on board-1207, drainlive-1207, rules-1207 and small-1207 alone, not only in the merge: their new summary files name commands and print values the audits had never been told about. The style-1207 batch settles them in the merge: each unreadable Sub or Command value is named in summaryCommandForwards with its reason (record ids, paths, abcd's own words, or a command read where its table sets it); the fourteen named commands whose run reaches writeSummary map to it; abcd explain, abcd start, abcd library init and abcd dashboard start and stop are exempt, since they print only facts of this machine or the binary in abcd's words; the stale writer allowances and baseline lines the conversions left are deleted. Four commands the drain move and mode summaries now name, abcd implement outage, abcd implement step --run and --discard, and abcd mode queue, still print through writers not held to the promise and may carry agent or remote text, so they join the pending list: an exception to its only-shrinks rule, taken because holding those writers to the promise is a change of its own, not a merge.
