---
schema_version: 1
id: "iss-2612232322543035"
slug: "abcd-site-setup-and-abcd-site-build-give"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/compose.go"
remedy: "Draw the block only where `.abcd/site.json` names the release files to offer, and draw nothing where it names none. Name the four files in abcd's own settings in the same change, and hold those names to the release matrix with the test that holds the constants today. Put the link to `checksums.txt` under the same setting. Test: a project without the setting has no `releases/latest/download/` address on any page, and abcd's own page keeps its links."
---

`abcd site setup` and `abcd site build` give another project's landing page a block `Latest release` with four links, for macOS and Linux. The links point at `abcd-darwin-arm64`, `abcd-darwin-amd64`, `abcd-linux-arm64` and `abcd-linux-amd64` in that project's own newest release. An npm package, a library or a web page has no such files, so four links at the top of its first page are dead. The names are constants in `internal/core/site/compose.go` (line 47), and `downloads` (line 643) draws the block wherever the repository has an address on the forge. No setting removes it, and an empty label in `site-src/ui.json` is refused. `abcd lint site` says `ok link-targets` and `every gate passes`, because it does not check these addresses. Seen in a small npm project. Other projects can meet it since v0.11.1. A project site built with `--project` has no such block.
