---
schema_version: 1
id: "iss-2612222356223782"
slug: "abcd-experiment-resume-can-refuse-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/resume.go"
remedy: "Refuse only when nothing free is left: no unmetered builder cell with tries left and no copy waiting to be scored. Apply that to both refusing cases, the cap that covers nothing and the spend that is not known. Otherwise return the remainder with a note for the plan screen naming the metered tries that will not be made. Correct the passage in commands/experiment.md that describes the refusal. Test with one local builder beside a metered one, and with local builders and a claude reviewer."
---

abcd experiment resume can refuse a stopped run outright although the work left in it is free. When what remains of the spending cap covers none of the paid tries left, capRemainder (matrix/resume.go) refuses the whole resume, so the tries left on local models, which cost nothing, and the scoring of copies already paid for cannot be had either. One Ctrl-C while a claude call is running reaches it, because a call that reports its cost only at its end is counted at all the cap it held. Local builders with a claude reviewer and two or more tasks are enough. Nothing recorded is lost: finished tries still report, and a new experiment can make the free tries again, at the same machine time and in a second report. A launch in the same state lets the local lane go on. No release held this code on 22 December 2026.

## A rate limit reaches the same state, added 2026-12-23

One reviewer reading that the provider's rate limit ends has the same effect as the Ctrl-C described above: the reading is counted at all the cap it held, and the resume is then refused. Nothing was tried; this was read in the code. The remedy covers it. Test it as well: end one reading on a rate limit, and expect the resume to offer the free work. Found by the review of the commits of 7 to 20 December 2026.

Added 24 December 2026, from a comparison of all the open records with each other: iss-2612230853275534 adds unanswered readings to the resume price and a Reviews row. Build the two together. When the cap covers no paid work, name that work only in the note, not in the price or the review count. Test: local builders, a paid reviewer and no cap left show a cost of nothing and name the readings that will not be made.
