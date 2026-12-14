---
id: dcn-2612131251364772
slug: abcd-update-has-no-flag-that-overrides
date: 2026-12-13
door: two-way
risk: low
reverse: "add an override flag to abcd update that skips catalogueHold, and document it in commands/update.md"
files: ["internal/core/update/catalogue.go", "internal/surface/cli/update.go"]
on_auto: true
---
2026-12-13 — abcd update has no flag that overrides the plugin catalogue hold before v1. This restates the product thinker's choice that update offers a release only once its plugin catalogue is verified to name it (iss-2612131157019899). The catalogue and the release live on the same forge, so a machine that can fetch the release can almost always read the catalogue; one that cannot reach raw.githubusercontent.com can still name a release older than the one installed, which reads no catalogue, or wait until the catalogue can be read. An override would bring back the split binary and plugin the hold exists to prevent.
