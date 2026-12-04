---
id: dcn-2612040751101718
slug: 1986-the-release-gate-reads-the-merge
date: 2026-12-04
---
2026-12-04 — #1986 (the release gate reads the merge queue's Linux check instead of re-running the tests) may go into the second cut of 4 Dec only once a security review approves its final head, judging that the gate binds the check to the queue run's job for the exact merge commit the tag names; the macOS suite still runs before the tag either way. Without that approval it waits for a later cut. Grounds: it changes what evidence the release job trusts, the second cut exists to test the faster process end to end, and the first run of a new trust path is the one a review must cover. Reverse: land it without the review, or hold it past the second cut.
