---
schema_version: 1
id: "iss-2612250401325055"
slug: "nobody-can-say-from-the-receipts-which"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "Add the range each return read (a delta's base, or that it was a full pair) to the review fact sheet, and add one command that prints the ranges and the gaps between them. Keep no text there: D7 of itd-2612181318193433 rules it out, and keeping it anywhere needs a decision of its own. A test records a full pair and a later delta, removes the worktree, and reads both ranges and no gap; an unread commit shows as a gap."
---

Nobody can say from the receipts which commits of a branch were reviewed. A review receipt holds the head, each verdict and a digest of each return, not the text, and it lies in one worktree's local tier; no command lists what was read and what was not. On one pull request of 44 commits the receipts stood at 2 heads, and finding the four other rounds took about 5 minutes (reported). A delta's receipt also names its base. The review fact sheet under abcd's home keeps each recorded round's head, verdicts and digests, but neither the text nor a delta's base. The model of each reviewer is the draft itd-2612181524314510's part. Any project with agent reviews has the same.
