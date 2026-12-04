---
schema_version: 1
id: "iss-2612022221066637"
slug: "a-declined-tool-call-reads-to-an-agent"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_stop.go"
remedy: "the stop hook's owed-work note says that a declined tool call declines that call only, that work owed goes on, and names the next owed item; the AWAY rules carry the same line"
resolution: "the stop check's owed-work note now says a declined tool call declines only that call and the owed work goes on, beside the next item it names, and the away block carries the same line (autonomy.DeclinedCallLine); the person's line on a stop the cap let go leaves it out"
impact: fix
---

A declined tool call reads to an agent as a stop on all work: on 2 Dec an agent held every lane for 16 minutes after one call was declined, replying that it was holding while the stop hook said work was owed, and left the release's lost shards and finished fixes untouched until the person asked why. The stop hook's owed-work note does not say what a declined call means.
