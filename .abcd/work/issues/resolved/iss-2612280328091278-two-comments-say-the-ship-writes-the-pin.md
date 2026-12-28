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
remedy: "Say in each comment which command writes the pin."
resolution: "The archive file's two comments say the ship only reports the digest, and its head comment, the cut outputs comment and the archive workflow test name launch pin as what writes the catalog pin."
impact: internal
---

Comments still say the ship writes the plugin catalog pin. The archive file says in two places that the committed digest is learned at the ship, the cut outputs comment lists the catalog pin and the surface snapshot among the paths the ship writes, and the archive workflow test says the ship pins the catalog. launch pin writes the pin and the snapshot, once the release is published.
