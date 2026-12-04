---
id: dcn-2612040503266687
slug: v0-18-1-lands-with-its-cross-check
date: 2026-12-04
---
2026-12-04 — v0.18.1 lands with its cross-check receipt's x-002 note unchanged: the note says the plain-text preview line's omission of not_measured was fixed before the roll, though deca81e6d took that clause back (the line is right without it). Grounds: the release gate reads no note, both delta reviews approved 7ffa851 with this noted, and a new commit would cost another hour-long preflight on the cut path. The note is corrected on a post-cut branch, with the same edit to the docs-currency receipt's stale 'names the content commit 192da4f' sentence. Reverse: edit both receipts on the release branch before it lands and run its preflight again.
