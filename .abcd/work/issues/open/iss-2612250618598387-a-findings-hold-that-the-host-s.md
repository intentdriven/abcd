---
schema_version: 1
id: "iss-2612250618598387"
slug: "a-findings-hold-that-the-host-s"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "stopwait builder, reading the stop's holds"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_findings.go"
remedy: "Write the findings mark only once the verdict has made the hold: hand the mark back beside the hold and save it after the answer is judged, or clear the newly marked names when the verdict lets the stop go; test a hold at the cap, then the next chain's stop"
---

A findings hold that the host's continuation cap refuses still leaves its entries marked as held for: the stop's findings part writes the session's mark before the away verdict is known, and the verdict then lets the stop go at the cap, so those entries are never shown in a hold and do not hold a later stop
