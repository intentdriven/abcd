---
schema_version: 1
id: "iss-2612132014156222"
slug: "the-copies-view-outside-abcd-update"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/level.go"
remedy: "Have copyStep read the same catalogue state abcd update reads (held, lagging, ahead of the binary) and advise the same thing: no plugin step while the catalogue has not named the binary's release or after a way back, naming why, and the host's plugin update only once the catalogue and the binary agree; a test draws the view for a held release and for a way back and finds no plugin update advised."
---

The copies view outside abcd update (copyStep in internal/core/copies/level.go, drawn by internal/surface/cli/copies_render.go, shown by abcd --version and abcd ahoy) still tells the person to run the harness's plugin update for a copy below the binary's release, and reads no plugin catalogue. Once iss-2612131157019899 makes abcd update hold a release until the catalogue names it and leave the plugin where it is on a way back, that advice disagrees with abcd update: after a way back to an older release, following it by hand moves the plugin above the binary, and while a release waits for its catalogue the view asks for a plugin update that would install the previous release.
