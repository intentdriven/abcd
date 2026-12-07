---
id: dcn-2612042107190922
slug: abcd-status-asks-the-forge-for-the
date: 2026-12-04
---
2026-12-04 — abcd status asks the forge for the record of pushes to a status branch's new name first, and reads the old name's record (abcd-status/<name>) only when the new one names no push; it never merges the two. A branch the person copies to its new name carries every old commit under one push by whoever copied it, so a merged record would name the copier as the pusher of announcements others sent; the old record names the real pushers while it exists. Only branches named by a login are asked about, and no release writes those any more, so the cost of the copy push winning once the old branch is gone falls on announcements that have already expired. Grounds: one record per branch keeps one forge call per branch per run, as before. Reverse in statusPushers in internal/surface/cli/status.go.
