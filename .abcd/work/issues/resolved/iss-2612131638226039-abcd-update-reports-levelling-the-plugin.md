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
remedy: "When the host's plugin update leaves the copy below the release, read the version abcd's marketplace catalog now offers (.claude-plugin/marketplace.json in the host's marketplace clone, beside the installed-plugins record copies.go already reads, after the host's own refresh); when it is older than the release, say the marketplace has not offered the release yet instead of reporting a failure, and when the catalog cannot be read, say so; the builder checks what the host's update refreshes before deciding whether the offer itself can be skipped up front."
resolution: "abcd update reads the plugin catalogue on the default branch before it swaps or levels anything, and holds the release, saying what it waits for, until the catalogue names it; a host update is no longer run for a release the catalogue has not offered (#2127)."
impact: fix
shipped_in: v0.19.1
resolved_by:
  commit: "0206041183"
---

abcd update reports levelling the plugin as failed when the marketplace has not offered the release yet. At 11:54Z on 13 Dec 2026 abcd update swapped the binary to v0.19.0 and offered to level the plugin to v0.19.0; the host's plugin update command answered that the plugin was already at its latest version (0.18.3), because the marketplace pin to v0.19.0 only merged at 14:56Z (#2112); abcd then reported the level as failed. The offer and the step are built in internal/surface/cli/update_level.go (levelForUpdate), which targets the release tag without reading what the marketplace currently offers. The gap recurs at every release: the catalog is pinned to a new release by a separate commit after the tag (18f19b570 for v0.19.0, 17dd99dfb for v0.18.3).
