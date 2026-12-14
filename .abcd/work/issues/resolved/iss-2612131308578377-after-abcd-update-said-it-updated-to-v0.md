---
schema_version: 1
id: "iss-2612131308578377"
slug: "after-abcd-update-said-it-updated-to-v0"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/level.go"
remedy: "Refresh the host's copy of abcd's marketplace with its own marketplace update command before the plugin update, as a step the person confirms or --yes runs; when the refresh fails, say so in abcd's words and run no plugin update; leave copies from other marketplaces as they are."
resolution: "abcd update now runs the host's marketplace update for abcd's marketplace before levelling each plugin copy from it, confirmed with the levelling or run under --yes, and runs no plugin update when that refresh fails, saying so"
impact: fix
---

After abcd update said it updated to v0.19.0, the host's own plugin update printed that abcd was already at the latest version (0.18.3), contradicting abcd's result, because the levelling ran the host's plugin update without first refreshing the host's local copy of abcd's marketplace, which was stale.
