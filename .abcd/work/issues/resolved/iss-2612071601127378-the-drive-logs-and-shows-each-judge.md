---
schema_version: 1
id: "iss-2612071601127378"
slug: "the-drive-logs-and-shows-each-judge"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "drain drive live test 7 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "Name the issue on each judge start and print its answer when it returns (judging iss-N; iss-N: yes, user-visible, lane opened / no, handed back / no answer, retry k of 6), on the screen and in the log; test that a judge round logs one start and one outcome"
resolution: "Each judge says the issue it judges as it starts and what it answered as it returns, on the screen and in the log"
impact: fix
resolved_by:
  commit: "6bce81155"
---

The drive logs and shows each judge launch as starting the drain-judge and nothing else: on 7 Dec 2026 it printed that line about every 25 seconds, five times in two minutes, with no issue named and no answer, so the person asked whether the drive was looping; the answers were in drain.json alone (four judged at 15:57:51, one lane opened).
