---
schema_version: 1
id: "iss-2612240314462166"
slug: "launch-ship-does-not-read-the-citation"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "the fix round on step 1 of spc-2612232334382302"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Have abcd launch ship read every preview row that can refuse, the citation baseline first, before it writes anything, with a test for each row that a release with no preview run first is refused and leaves the tree as it was."
---

launch ship does not read the citation baseline. The preview puts the baseline's refusals into would_refuse_on (citationRefusals in internal/core/launch/dryrun.go), and nothing on the way of a real cut reads them: neither PrecheckPayload in internal/core/launch/render.go nor runShipIngest in internal/surface/cli/ship.go, and no workflow, script or Makefile target reads would_refuse_on. So a cut made without reading the preview is prepared past a citation baseline the preview would refuse on. In this repository the release workflow then refuses it before anything is published, since it runs abcd lint docs --release-gate; a repository whose release has no such step publishes it. It was so before the rate table's own check went into the ship (itd-2612232132490271), which was found beside it.
