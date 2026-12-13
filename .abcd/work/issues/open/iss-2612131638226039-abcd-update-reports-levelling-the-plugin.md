---
schema_version: 1
id: "iss-2612131638226039"
slug: "abcd-update-reports-levelling-the-plugin"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update_level.go"
remedy: "Before offering to level, read the version the marketplace currently offers; when it is older than the release, say the marketplace has not offered it yet and skip the step rather than reporting a failure."
---

abcd update reports levelling the plugin as failed when the marketplace has not offered the release yet. At 11:54Z on 13 Dec 2026 abcd update swapped the binary to v0.19.0 and offered to level the plugin to v0.19.0; the host's plugin update command answered that the plugin was already at its latest version (0.18.3), because the marketplace pin to v0.19.0 only merged at 14:56Z (#2112); abcd then reported the level as failed. The offer and the step are built in internal/surface/cli/update_level.go (levelForUpdate), which targets the release tag without reading what the marketplace currently offers.
