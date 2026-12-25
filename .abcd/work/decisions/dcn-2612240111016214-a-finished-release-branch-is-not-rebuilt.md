---
id: dcn-2612240111016214
slug: a-finished-release-branch-is-not-rebuilt
date: 2026-12-24
door: two-way
risk: low
reverse: "Take the commit into the release branch and renew its receipts, its two reviews and its full run."
on_auto: true
---
2026-12-24 — A finished release branch is not rebuilt when a change that touches only tests lands beside it. The release job judges the receipts by the commit they name; no reviewer of the release judges test files, although the local receipts check counts them as read; and the joined tree is tested twice on Linux and on five Mac machines before the tag. Applied at 00:15 GMT on 24 December for the release that follows v0.19.1.
