---
schema_version: 1
id: "iss-2612040956085416"
slug: "the-plugin-marketplace-names-a-release-s"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "plugin update to v0.18.1, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: ".claude-plugin/marketplace.json"
remedy: "Move the marketplace entry only after the archive is published: the ship pull request keeps the previous release's URL and sha256, and the release run's last step, after the upload succeeds, commits the new entry, so a listed archive always exists."
resolution: "launch ship leaves the marketplace entry on the previous release's archive, the release gate accepts that pin, and the new launch pin verb moves the entry only once the release serves its archive and checksums"
impact: fix
resolved_by:
  commit: "2e394ea871e89a5242c79cbd451bfaef59836173"
---

The plugin marketplace names a release's archive before the archive exists: the ship pull request commits marketplace.json's v0.18.1 URL, it merged at 07:59Z on 4 December, and the release run that uploads abcd-plugin-v0.18.1.zip failed its verify job at 09:43Z, so every plugin update since the merge has failed with HTTP 404 and keeps failing until a release run publishes. dcn-2609230000000015 named this window between the ship merge and the asset upload, to be confirmed and then closed or documented; it is now confirmed and is hours long, and unbounded when a release run fails.
