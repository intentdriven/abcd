---
schema_version: 1
id: "iss-2612231532198939"
slug: "a-person-who-capped-a-drive-with-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drive_bound.go"
remedy: "Where the count is known, print `--max` as the cap less the lanes opened, both in `resumeCommand` and in `driveRun`; the loop hands its count back in the result. Where nothing is left, say that the cap is used up, never `--max 0`, which means no cap. The start's line and `abcd update`'s line cannot know the count, so the page and the plan say that it begins again. Best fixed together with iss-2612131638151608, whose remedy of carrying every flag as it was would keep this fault. Test, seen failing first: cap 3, two lanes opened, a stop now; the resume line ends `--max 1`. Another at the cap with a lane set aside."
---

A person who capped a drive with `abcd drain --drive --max <n>` and carries it on by the printed command allows more new lanes than they chose. `resumeCommand` (`drive_profile.go`) passes the whole cap, never what is left of it, and `driveRun` (`drain_drive.go`) builds the end's line again the same way. A typed start counts from zero. With `--max 3`, two lanes opened and a stop now, the command still says `--max 3`: the new drive takes up the interrupted lane and may open three more. Not affected: a drive that moves itself to a new release carries its count, and each typed start shows the cap before its yes. None of 24 stored drive logs had a cap. Read in the code; no test was run.
