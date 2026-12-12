---
id: dcn-2612051258238016
slug: the-dashboard-s-live-stream-is-opened
date: 2026-12-05
---
2026-12-05 — The dashboard's live stream is opened with a per-start token the board hands its own page. Each start of the dashboard server draws a fresh random token, held only in memory; /board.json carries it as stream_token, and /events answers only a request that names it, beside its Accept, Origin and fetch-metadata checks. Grounds: the dashboard is served over plain http on the tailnet, where browsers send no fetch metadata, and the token lets the stream tell the board's own page from any other request without a cookie or a new dependency; a page that outlives a restart follows it by refetching the board. Reverse by dropping the token check (and the stream_token field) once the dashboard is served over HTTPS, where the fetch-metadata checks alone decide.
