---
id: dcn-2612140911505487
slug: the-guard-hook-reads-a-main-session
date: 2026-12-14
on_auto: true
---
2026-12-14 — The guard hook reads a main-session shell call's text for host-held shapes before it knows whether the session is away, because knowing that needs the away store, which takes locks, and the read is bounded by a work budget so it cannot hold back the registry's verdict; a sub-agent's call is judged unattended from agent_id before its text is read.
