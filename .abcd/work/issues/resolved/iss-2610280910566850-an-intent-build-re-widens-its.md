---
schema_version: 1
id: "iss-2610280910566850"
slug: "an-intent-build-re-widens-its"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "autonomous-run-2026-10-28"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement"
remedy: "Reserve per lane: at each step the run reserves the open lanes' own packages (from the spec step's packages: list), widening only when a lane opens that needs more, and a renewal keeps the narrowed set."
resolution: "Fixed by 0c9693979, first released in v0.17.1; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.1
resolved_by:
  commit: "0c96939798c905151ff41b599b77333cb15bd7b3"
---

An intent build re-widens its reservation to the spec's whole footprint at every step, instead of reserving only the packages of the lanes it has open. A spec footprint that names whole packages (or the whole of commands/) then overlaps peers' narrow file reservations, so the build's renewal at land is refused until the peer releases by hand, and a hand-narrowed reservation is widened again at the next step. Seen 26-28 Oct on run-2610252354599453: a peer's commands/land.md and commands/guard.md reservations blocked lane 1's renewal.

2026-11-09: seen again in the autonomous run of 7 Nov: two lanes of the same run blocked each other through the spec-wide footprint, the checklist spec naming the whole internal/surface/cli package while one lane held one file in it, and build could not tell a holder from the same run from a peer's; the second lane was narrowed to its step under a hand reservation. iss-2610230839002949 lists the other sightings.
