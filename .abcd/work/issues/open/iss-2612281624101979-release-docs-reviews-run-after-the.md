---
schema_version: 1
id: "iss-2612281624101979"
slug: "release-docs-reviews-run-after-the"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviews/docs.go"
remedy: "Refuse the release reservation while the docs-currency review or the brief cross-check is owed on the default branch or its receipt does not say PROMOTE, and have the launch page run both and land their corrections before the approval is asked for"
---

The docs reviews of a release can run after the release approval, and each correction then costs another full round. For v0.19.3 a docs review ran about an hour before the approval and its 23 points were being fixed as it was given; the docs-currency review and the brief-surface cross-check ran after it, and their corrections took several more commits on the release branch, each needing its reviewers again and, where one was already running, stopping the full test run. More than thirty sentences were corrected in all (reported). Of the 25 hours from the release approval to publication, about 3.5 went on corrections after the approval. abcd already says when these reviews are owed (the "docs owed:" line of launch --dry-run and of launch ship, and the board; iss-2612130843507901, dcn-2612130920522867, dcn-2612131008543286), but it is a report: nothing holds a release for it, and the release run's receipt gate refuses only at the end. To be built in the next release.

What to build. The docs-currency review and the brief-surface cross-check run against the default branch, and their corrections are on it, before the release's own steps begin. The first of those steps is the release reservation (abcd reserve rel-vX.Y.Z): it refuses, pushing nothing, while either review is owed on origin's default branch, naming each owed gate and the command abcd launch receipts --carry <commit> that starts it. reviews.DocsReviewOwed (internal/core/reviews/docs.go) answers the question today, with one gap to close: it takes a committed receipt as read whatever verdict it holds, so a review that found something still to correct must count as owed until a PROMOTE receipt covers the corrected text. A repository with no docs receipt is not armed and is not refused. commands/launch.md puts the reviews and their landing under "Before step 1", ahead of asking anyone to approve the release; the doc-fidelity review, which is labelled with one commit (docs fidelity record), is recorded again if a later landing changes the tree.

Done when: a test reserves a release on a tree whose brief, command pages or docs differ from the last receipts and is refused, naming the gate; the same with a receipt that does not say PROMOTE is refused; with both gates read and PROMOTE it reserves; a repository with no receipts reserves as before.
