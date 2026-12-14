---
id: dcn-2612131417099703
slug: on-a-way-back-or-any-named-release-older
date: 2026-12-13
door: two-way
risk: low
reverse: "let the levelling run the host's plugin update for a named older release again, in internal/surface/cli/update.go and update_level.go"
files: ["internal/surface/cli/update.go", "internal/surface/cli/update_level.go"]
on_auto: true
---
2026-12-13 — On a way back, or any named release older than the one the plugin catalogue names, abcd update plans no host step for the plugin copies: the host's plugin update installs only the release the catalogue names, so it cannot take a copy back to an older release, and running it would leave the copy above the binary. Each affected copy is drawn in words, saying the plugin stays where it is, and no marketplace refresh or plugin update runs. A way back reads no catalogue for this, so dcn-2612131251364772's offline way back stays open; a named release the binary already stands at reads the catalogue to tell which case it is.
