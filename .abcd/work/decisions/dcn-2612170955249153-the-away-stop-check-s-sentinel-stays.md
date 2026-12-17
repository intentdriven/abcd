---
id: dcn-2612170955249153
slug: the-away-stop-check-s-sentinel-stays
date: 2026-12-17
on_auto: true
---
2026-12-17 — The away stop check's sentinel stays inside abcd's home folder (~/.abcd.noindex/away-sentinels/), not in the person's home folder itself: a new dotfile in every user's home is a product choice the person has not made, and the sentinel still catches a delete that reaches abcd's home folder before the away record. It would not have caught the 17 Dec delete, which left abcd's home folder standing, so the wider placement is queued for the person. Reverse by laying the sentinel directly in the home folder once the person rules for it.
