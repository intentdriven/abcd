---
schema_version: 1
id: "iss-2612231331463721"
slug: "a-packed-lifeboat-that-a-macos-file"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "lifeboatkeep-1223: making a re-pack ask before it removes later work"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/embark.go"
remedy: "Leave a regular file named .DS_Store out of the lifeboat walk that verification and embark read, with a test that embarks a lifeboat holding one."
resolution: "The walk that lifeboat verification and embark read leaves out a regular file named .DS_Store, and nothing else."
impact: fix
---

A packed lifeboat that a macOS file manager has shown gains a .DS_Store file, which the manifest check counts as part of the sealed set: verifyManifest skips only the excluded set, so embark probe and embark from would refuse the lifeboat as tampered with. Read from internal/core/lifeboat/embark.go (walkLifeboatFiles, verifyManifest); not yet run.
