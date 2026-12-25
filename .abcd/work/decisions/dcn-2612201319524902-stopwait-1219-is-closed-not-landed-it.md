---
id: dcn-2612201319524902
slug: stopwait-1219-is-closed-not-landed-it
date: 2026-12-20
on_auto: true
---
2026-12-20 — stopwait-1219 is closed, not landed: it fixed the same away stop-check stall that #2195 (stopqueue-1220) landed, and merging it would undo three of #2195's choices (the no-receipt guard, counting every repository's runs, reading the person's own slot count). The one hole it closes that main lacks, counting a preflight parked at its race gate as holding a slot above one slot, is rebuilt alone on main as stopgate-1220. Grounds: an Opus comparison of the two branches on 20 Dec. Reverse by reopening stopwait-1219 and rebuilding it on main.
