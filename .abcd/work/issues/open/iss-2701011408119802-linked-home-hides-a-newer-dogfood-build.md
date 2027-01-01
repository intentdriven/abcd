---
schema_version: 1
id: "iss-2701011408119802"
slug: "linked-home-hides-a-newer-dogfood-build"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_newer.go"
remedy: "Resolve links in both the store folder and the started path before comparing; test first with a home that is a link and a resolved started path, expecting the tip of the store as the candidate."
---

On Linux, with a home folder reached through a symbolic link, a drive started from a dogfood build never learns of a newer reviewed build. driveNewerCandidate asks whether the started path begins with the store under the home folder as it is written (internal/surface/cli/drain_drive_newer.go:108-113), while the system reports the started file with links resolved. The drive then watches the file of its own commit, which never changes, and says nothing.
