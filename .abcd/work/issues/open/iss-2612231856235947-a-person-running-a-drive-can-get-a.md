---
schema_version: 1
id: "iss-2612231856235947"
slug: "a-person-running-a-drive-can-get-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "In `forgeRefusal`, and in `armLane`'s own refusal without a merge queue, log a rate limit named in `gh`'s own words (or HTTP 429), and a `gh` stopped by `ForgeTimeout`, with the count of 0 that `pathHeld` uses, so the 60-minute limit applies. Use `%w` in `exitError`, or the timeout cannot be matched. Keep `Since` by kind, not words, and reword the reason. Leave `IsNetworkFailure`: a limit taken as an outage is never counted, although origin still answers. Missing rights stay a plain refusal. Tests, failing first: four limit answers then success, and the lane lands, with and without a queue; a hang past a shortened timeout waits. Unchanged: a lasting limit goes back at 60 minutes, a rights 403 after three."
---

A person running a drive can get a finished, reviewed and tested issue lane handed back because GitHub's request allowance was used up, or `gh` gave no answer for two minutes three times running, between the push and the arming. They finish it by hand; a bundle is split and each issue built again. `IsNetworkFailure` knows neither case, so `forgeRefusal` makes a plain refusal and `noteRefusal` counts it: three identical ones hand the lane back. GitHub's words for this (`API rate limit exceeded`, `secondary rate limit`) are general knowledge, not checked. Read in the code and calculated; not seen on this computer, and no test was run.
