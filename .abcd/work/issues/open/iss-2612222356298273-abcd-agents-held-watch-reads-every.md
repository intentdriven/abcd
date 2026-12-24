---
schema_version: 1
id: "iss-2612222356298273"
slug: "abcd-agents-held-watch-reads-every"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/agents_held.go"
remedy: "Inside the watch loop only, keep each transcript's size, modification time, whether it was read as recent or a day old, and the pending calls found; read a transcript again only when one of the first three changes, and work out the ages afresh. Reading only the appended bytes is not worth its complexity at this cost."
---

abcd agents held --watch reads every recent sub-agent transcript again in full at each poll, although a held agent's transcript has not changed. Measured at 0.36 to 0.5 seconds of one core for about 140 MB of transcripts, every two minutes by default. The files come from memory after the first poll, so the disk is hardly touched.
