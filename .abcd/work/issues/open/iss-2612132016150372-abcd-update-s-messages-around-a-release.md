---
schema_version: 1
id: "iss-2612132016150372"
slug: "abcd-update-s-messages-around-a-release"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/update"
remedy: "Draw a foreign-marketplace copy under a hold as not abcd's catalogue's to judge, and leave it out of the hold; word a catalogue ahead of the latest release as a withdrawn release and name abcd update <tag>; give a person who named a release a remedy that names the same release; and say in install.md that a bare update never parts the binary and the plugin, while a named release older or newer than the catalogue's leaves the plugin where it is. Each with a test that draws the case and reads the line."
---

abcd update's messages around a release held for its plugin catalogue (iss-2612131157019899, branch update-1213) say four things that are not quite true. (1) Under a hold, a plugin copy from another marketplace is drawn as waiting for abcd's catalogue, which says nothing about it (internal/surface/cli/update_level.go, the held copy line). (2) A bare update against a catalogue that names a release newer than the latest, a withdrawn release, is worded as a lagging catalogue, and its remedy omits abcd update <tag>, which would work (internal/core/update/catalogue.go). (3) The levelling hold's remedy sends a person who named a release to a bare abcd update, which takes the latest instead (composed in internal/core/update/catalogue.go, said by internal/surface/cli/update.go). (4) docs/how-to/install.md says abcd update never leaves the binary and the plugin on different releases, which the same paragraph's last sentence and the way-back paragraph contradict: it holds only for a bare update.
