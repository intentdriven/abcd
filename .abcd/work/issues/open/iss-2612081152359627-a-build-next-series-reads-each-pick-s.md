---
schema_version: 1
id: "iss-2612081152359627"
slug: "a-build-next-series-reads-each-pick-s"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "review of handbacks-1208b, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop"
remedy: "Re-read the outcome of picks recorded as pull-request on each call, or state in commands/build.md that the outcome is as of the call that moved the series on"
---

A build next series reads each pick's outcome once and then keeps it: a pick recorded as waiting only for a merge, whose lane is later handed back or whose pull request is closed unmerged, still counts as done in the series.
