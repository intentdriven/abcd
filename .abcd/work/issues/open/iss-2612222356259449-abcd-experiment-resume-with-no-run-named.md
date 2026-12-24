---
schema_version: 1
id: "iss-2612222356259449"
slug: "abcd-experiment-resume-with-no-run-named"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/resume.go"
remedy: "Have Unfinished return its unread count with the runs, taking the runs PrepareResume has already listed; word the refusal from that number; carry the note on Resuming and on ErrSeveralUnfinished; and print Resuming.Notes above the plan, which the resume screens do not do today. Test with two unread labs, with three unread runs, and with one unread run beside one readable one."
---

abcd experiment resume with no run named can miscount the runs it could not read, or not mention them. PrepareResume (experiment/resume.go) adds the number of notes, which is 0 or 1, to its own count instead of the number the note carries, so two unreadable labs are reported as three and three unreadable runs as one. When exactly one unfinished run can be read, the note is dropped and that run is taken as the only one, so a newer stopped run that cannot be read goes unmentioned. The branch for several unfinished runs drops the note too.

Added 23 December 2026: a wrong run id to `abcd experiment report` or `resume` is answered with `abcd lab --list`, which shows no run id. Naming the newest ids in the refusal is enough, without repeating the text typed. Read in the code; no test was run.
