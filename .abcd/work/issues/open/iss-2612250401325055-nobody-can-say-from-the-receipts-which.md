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

Nobody can say from the receipts which commits of a branch were reviewed. A review receipt holds the head, each verdict and a digest of each return, not the text, and it lies in one worktree's local tier; no command lists what was read and what was not. On one pull request of 44 commits the receipts stood at 2 heads, and finding the four other rounds took about 5 minutes (reported). A delta's receipt also names its base. The review fact sheet under abcd's home keeps each recorded round's head, verdicts and digests, but neither the text nor a delta's base. Which model each reviewer was is the part of itd-2612161516007424, which supersedes the draft itd-2612181524314510. Any project with agent reviews has the same.

## Note, 25 December 2026, twenty-third round

The receipts also leave out who read. A receipt entry holds a return's file name, verdict and digest (read in `internal/core/landing/review.go`), and the fact sheet holds a model for each reviewer, not which agent it was. A reviewer that comes back is then recorded like a fresh one, though a project may ask for a fresh agent at every review, as dcn-2612230812482298 does. On one branch a fault passed two looks by the same reader and was found by a new one (reported). One session wrote a script over the reviewers' transcripts to say when each fault was first passed (about 5 minutes, estimated). Asked for: the sheet keeps an id of the agent that returned each verdict, and the command in the remedy shows for each round whether that agent had read the branch before.
