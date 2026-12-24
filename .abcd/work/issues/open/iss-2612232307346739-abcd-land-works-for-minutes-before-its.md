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

`abcd land` works for minutes before its push and prints no line, so it looks like a hang. On 23 December 2026 a landing of a branch that resolves 67 records worked in that state for over six minutes (measured, below). It posts one announcement for each issue, intent or pull request that the branch's commits name in a `Refs:`, `Resolves:` or `Delivers:` line and that is already public, each with its own `git ls-remote`, `git fetch` and `git push`, about 6 seconds apiece (61 of them from 22:59 to 23:05, worked out from the commit times on the status branch): `AnnounceBeforePush` in `internal/core/claim/announcepush.go` calls `Announce` once for each item (read in the code). Each announcement lasts 30 minutes, so the first may run out before the pull request is open, and together they fill the status lines that peers read. A second report the same evening, of a landing of 458 commits, says that the command printed nothing while it checked, for several minutes, and that only the process list showed it. iss-2611011155419019 and iss-2610170814081317 are about which items are announced, not how. iss-2612161110146771 asks for a working line on any slow command, at a terminal only; this record is about the many pushes, and about a line that also shows where no terminal is attached. Any project that lands several issues in one change has the same.

## Figures 2026-12-23, fifth round

Measured on the release bundle (67 records resolved, 458 commits). The first `abcd land` started at 22:59 and pushed the branch at about 23:06, over six minutes, nearly all of it one look at the remote, one fetch and one push for each announcement; the branch's own push took seconds. It stops there, because it opens no pull request and composes no text for a branch of more than 200 commits. A second `land`, to arm the pull request, started at 23:07 and failed at 23:11 because git could not read the login: the account's git configuration had been overwritten a minute before (iss-2612232316506102), which is not a fault of `land`. A third started at 23:12. The later runs looked as if they posted everything again. The status branch shows that the second did not: at 23:13 it held exactly one announcement for each of 61 items, posted from 22:59 to 23:05, and `AnnounceBeforePush` skips one that still stands. Each later run still asks the remote and fetches once for every item before it knows that, and prints nothing while it does.

Asked for: one commit and one push for all announcements of a landing, and one fetch for all of them, so that a second run within their 30 minutes is quick.

## Note, 24 December 2026, fourteenth round

On 24 December `abcd land` also printed nothing while it waited for GitHub, 9 minutes in one case, and looked hung. Asked for as well: one line for each look. Test, failing first: a landing whose forge answers only on the third look prints a line at each look.
