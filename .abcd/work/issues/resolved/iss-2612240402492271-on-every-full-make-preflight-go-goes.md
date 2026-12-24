---
schema_version: 1
id: "iss-2612240402492271"
slug: "on-every-full-make-preflight-go-goes"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testshard/testshard.go"
remedy: "In `mergeLogs`, write each line once, in the order it first came. Compare whole lines, not hashes. Keep every `chdir` line and forget the seen lines there, since a relative name then means another file. Read with no limit on a line's length. If a log cannot be read to its end, leave no merged log, so Go stores nothing. Tests, seen failing first: repeated `stat` and `getenv` lines come out once per section, with one relative name kept on both sides of a `chdir`; an unreadable log leaves no merged one. Then time one reuse before and after."
resolution: "Fixed by #2225: the joined log of a package run as several processes now writes each line once between one chdir and the next, compared whole and read as a stream with no limit on a line's length, and a part's log that is missing, empty or broken off leaves no joined log (TestTheJoinedLogKeepsEachLineOncePerFolder, TestALongLineIsJoinedWhole, TestAPartWithoutAWholeLogLeavesNoJoinedLog). On one stored log of 3.12 GB the joined log is 55.8 MB, written in 2.1 seconds. The change records no timed reuse before and after, which the remedy also asked for."
impact: internal
resolved_by:
  commit: "dedbefe483"
---

On every full make preflight Go goes through a loop test log that repeats each line about 120 times. Go logs every file and variable a test looks at. It goes through that log line by line when it stores a result, and again before it reuses one. `mergeLogs` joins the logs of a split package's three processes and keeps every repeat. One stored log of `internal/core/implement/loop`, of 24 December 2026, holds 48.1 million lines (3.2 GB). Only 388,629 differ, counted afresh after each `chdir`. With such a log, one reuse took 10 min 50 s: a single measurement, from file times on a busy machine, in a race stage of 28 minutes with other tests beside it. Storing a larger log was seen to take about 10 minutes (iss-2611202032159749). At the measured cost per line the short log would take about 5 seconds (calculated). When only a variable changed, Go goes through the log twice before the tests and once after, by its source. The race gate stays held meanwhile. No result is wrong. iss-2611070737220024 made this log shorter; neither says that nearly all lines repeat.

Added 24 December 2026: the joined log also fills the disk. Go keeps it in its build cache, 3 to 5 GB for each full run that tested the loop package (four such logs seen in December 2026), until its own cleaning removes entries unused for some days. With each line once it would take some tens of megabytes (55 MB counted for the log above).
