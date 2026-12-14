---
id: dcn-2612140911505487
slug: the-guard-hook-reads-a-main-session
date: 2026-12-14
on_auto: true
---
2026-12-14 — The guard hook reads every shell call's text for host-held shapes before it asks whether the call is attended, and reads the away store, which takes locks, only once the text holds a shape; a sub-agent's call is unattended from agent_id alone. The reading cannot hold back the registry's verdict, which is decided first, because three bounds hold together: a command longer than 64 KiB is not read at all, every step of the reading draws on a work budget proportional to the text (with the readers' nesting capped too), and the hook waits on the reading for 250 ms at most. Past the deadline, or on a reading that fails, an attended call keeps the registry's verdict alone and an unattended one is refused as unreadable.
