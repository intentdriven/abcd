---
schema_version: 1
id: "iss-2612280328091278"
slug: "two-comments-say-the-ship-writes-the-pin"
severity: "nitpick"
category: "documentation"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/cutoutputs.go"
remedy: "Say in both comments which command writes the pin."
resolution: "Both comments say the ship only reports the digest and launch pin writes the catalog pin and the snapshot."
impact: internal
---

Two comments still say the ship writes the plugin catalog pin. The archive file says the committed digest is learned at the ship and held by the release workflow, and the cut outputs comment lists the catalog pin and the surface snapshot among the paths the ship writes. launch pin writes both, once the release is published.
