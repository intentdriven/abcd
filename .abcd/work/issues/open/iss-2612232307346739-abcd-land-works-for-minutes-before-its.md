---
schema_version: 1
id: "iss-2612232307346739"
slug: "abcd-land-works-for-minutes-before-its"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/announce.go"
remedy: "Publish all announcements of one landing in one push, and print a line saying how many are being posted and what runs next; a test lands four records and counts one push of the status branch."
---

`abcd land` works for minutes before its push and prints no line, so it looks like a hang. On 23 December 2026 a landing of a branch that resolves 67 records had run for over five minutes in that state (the total was not yet measured). It posts one announcement per record, each with its own `git ls-remote` and `git push`, about 4 to 6 seconds apiece: `AnnounceBeforePush` in `internal/core/claim/announcepush.go` calls `Announce` once for each item (read in the code). Each announcement lasts 30 minutes, so the first may run out before the pull request is open, and together they fill the status lines that peers read. A second report the same evening, of a landing of 458 commits, says that the command printed nothing while it checked, for several minutes, and that only the process list showed it. iss-2611011155419019 and iss-2610170814081317 are about which items are announced, not how. Any project that lands several issues in one change has the same.
