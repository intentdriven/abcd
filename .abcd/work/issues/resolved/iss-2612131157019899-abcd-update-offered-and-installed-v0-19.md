---
schema_version: 1
id: "iss-2612131157019899"
slug: "abcd-update-offered-and-installed-v0-19"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "the v0.19.0 update on the release-only account, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update_level.go"
remedy: "Offer an update only once every host plugin catalogue abcd publishes to (the Claude Code marketplace today) is verified to name that release's archive and checksum; until then say the release is out but its catalogue is not, and name what it waits on. The product thinker prefers this over installing the binary and reporting the catalogue gap afterwards, since it never leaves the binary and the plugin on different releases."
resolution: "abcd update and update --check read the host plugin catalogue on the default branch and hold a release until its entry names the release archive with the sha256 the release publishes, failing closed when the catalogue or that digest cannot be read; while held, update installs nothing, and a binary already at the release levels no plugin copy, each naming what the release waits on and the install shape's next step"
impact: fix
resolved_by:
  commit: "1c4998fe9c"
---

abcd update offered and installed v0.19.0 the moment the release was published, then tried to level the plugin and left it at v0.18.3, saying only that the host's update left it there and to run the same command again. The real cause was that the marketplace catalogue on the default branch still pointed at the v0.18.3 archive, because the catalogue is repointed on its own pull request after the release publishes, so re-running could not succeed until that landed. The binary and the plugin then disagree, and the person is told to retry a command that cannot work yet.
