---
id: dcn-2612041842553603
slug: the-heartbeat-s-forge-listing
date: 2026-12-04
---
2026-12-04 — The heartbeat's forge listing (spc-2610040741034208 step 5, D38) is one GraphQL read of the first 100 open pull requests, and the merge queue is derived from the entries those pull requests carry, ordered by position; a listing showing fewer than are open is kept marked partial rather than paged. Titles are cut to 80 runes and sanitised as one line before they are kept, and again as they are read back. The verb prints the counts in its no-change summary and in --json's forge_listing, never in the per-change lines, so a listing that moved is not a change. A failed read is kept as not answered with a fixed reason, never the forge client's words. Grounds: one bounded call per heartbeat keeps the check fast and the file within its bound, and the dashboard needs only the default branch's one queue. To reverse: page the listing or read Repository.mergeQueue directly in landing.ReadOpenPullRequests, change autonomy.ForgeTitleRunes, or add a counts line to the plain output in implement_heartbeat.go.
