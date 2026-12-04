---
id: dcn-2612040946459832
slug: v0-18-1-s-release-run-failed-in-verify
date: 2026-12-04
---
2026-12-04 — v0.18.1's release run failed in verify on TestTheLoopsResumeCommandCarriesTheDriveOnToItsEnd, a test that pinned a drive end of 08:30:15Z on 4 Dec and read the real clock, so it fails on every run from then on, on main and on every pull request. The test fix (testclock-1204) lands from the worktree cutting v0.18.1 while the release reservation holds, and the release run re-runs on the push to main. Grounds: the tag must not wait on unrelated merges, and the hold names the cutting copy as the one that may merge before the tag. Reverse: release the reservation and land the fix as an ordinary change.
