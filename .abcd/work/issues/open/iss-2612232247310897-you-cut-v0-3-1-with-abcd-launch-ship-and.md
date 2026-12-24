---
schema_version: 1
id: "iss-2612232247310897"
slug: "you-cut-v0-3-1-with-abcd-launch-ship-and"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/derive.go"
remedy: "In the preview and the first step of `abcd launch ship`, read the declared version file, or else `package.json`, `pyproject.toml` or `Cargo.toml`, and print one line where it differs from the next version: set it in the release change. Without a tag, add: if that version is already published, tag its commit first. Print it and do not refuse, since a new project usually starts at 0.1.0 or 1.0.0. Test both lines, and a matching file without one."
---

You cut v0.3.1 with `abcd launch ship`, and `package.json` still says 0.3.0. Neither the preview nor the cut mentions it, even where you named that file as the place of your version: `abcd launch manifests --tree public` answers `consistent`, because it compares the listed files with each other and not with the release. `commands/launch.md` does say that a cut writes no version into these files. The first release has a second side. The next version is derived from tags alone (`internal/core/changelog/derive.go:114`). A Python package at 2.3.0 with no tag was first refused for its missing changelog, with the advice to tag an earlier release. Once `abcd launch scaffold` had written the changelog, that question was gone and the cut offered v0.0.1. The number is shown before you merge. Cuts read tags alone since v0.4.0; the first cut without a tag is new in v0.19.2, and before it projects other than abcd's own were refused. Seen in a Python and an npm project, with the forge simulated.
