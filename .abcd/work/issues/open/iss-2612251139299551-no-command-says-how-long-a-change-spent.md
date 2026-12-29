---
schema_version: 1
id: "iss-2612251139299551"
slug: "no-command-says-how-long-a-change-spent"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "friction round 21 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landings/forge.go"
remedy: "Ask for createdAt and the pull request's timeline items for entering and leaving the merge queue in prSelection (internal/core/landings/forge.go), keep them on the row, print them in --json, and print the minutes spent on the pull request and in the merge queue in the list form, counting each stay of a change that was taken out and queued again. Test over a faked forge answer with one removal, and one row with no queue."
---

No command says how long a change spent on its pull request and in the merge queue. abcd landings lists how each change landed and reads each pull request's merge time from the forge, but not when it was opened, queued or taken out, so the times are read by a script written for it, at every merge. Any project with a merge queue has the same.

## Figures 2026-12-25

Read from GitHub by script, as minutes from opening to first entering the queue, then from there to the merge: #2241 3 and 56, #2242 4 and 81, #2243 4 and 96, #2244 3 and 82, #2245 4 and 68, #2246 4 and 69. #2243 was taken out by hand once and queued again a minute later. Several of these entries were in the queue at the same time, so part of each figure is waiting behind another.
