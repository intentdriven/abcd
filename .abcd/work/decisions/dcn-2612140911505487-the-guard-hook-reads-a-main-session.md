---
id: dcn-2612140911505487
slug: the-guard-hook-reads-a-main-session
date: 2026-12-14
on_auto: true
---
2026-12-14 — The guard hook reads every shell call's text for host-held shapes before it asks whether the call is attended, and reads the away store, which takes locks, only once the text holds a shape; a sub-agent's call is unattended from agent_id alone. The reading cannot hold back the registry's verdict, which is decided first, because three bounds hold together: a command longer than 64 KiB is not read at all; the work that can repeat over the same text (each character a scan visits, and each word a walk steps, charged its length) draws on a work budget proportional to the text, the passes that read each word once more add no more than that, and the readers' nesting is capped too; and the hook waits on the reading for 2 seconds at most, a margin for a machine under load, since a bounded reading of 64 KiB takes a small fraction of it. Past the deadline an attended call keeps the registry's verdict alone and an unattended one is refused with the deadline's own reason; a reading that fails is refused as unreadable. When the reading and the deadline are ready together, the reading's answer is taken.
