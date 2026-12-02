---
schema_version: 1
id: "iss-2610222359046244"
slug: "abcd-build-and-abcd-reserve-refuses-a"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "lane D merge-gate build start"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim"
remedy: "List every live reservation that overlaps the footprint in one refusal, each with its key, holder, expiry and the overlapping paths (a directory footprint named as such), so the person can route round all of them at once."
resolution: "The overlap refusal now collects every live reservation the footprint shares a path with and backs off once, naming each with its holder, expiry and shared paths, a directory named as one, bounded at eight reservations and four paths each."
impact: fix
---

abcd build (and abcd reserve) refuses a reservation by naming only the first footprint path that overlaps a live reservation, so a build whose footprint collides with several reservations is refused once per collision: on 2026-10-22/23 the merge gate's build (itd-2610150602547271, since shipped) was refused in turn on internal/core/implement/loop/land.go (iss-2610120138028442, still open), internal/surface/cli/cli.go (iss-2610171110154902, since resolved; a second reservation, for an issue filed on the unmerged fix/autonomous-permission-ask-denied branch, held it too, unnamed) and internal/core/landing/config.go (iss-2610222014550692, a directory footprint, since resolved), each discovered only after the previous one was routed round.
