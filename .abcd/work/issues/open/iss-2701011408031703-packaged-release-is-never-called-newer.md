---
schema_version: 1
id: "iss-2701011408031703"
slug: "packaged-release-is-never-called-newer"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_newer.go"
remedy: "Return the version of the target whatever its refusal; test first that a drive whose target refuses self-update still calls a later release newer."
---

A drive run from a release that does not update itself, such as one from a package manager or a plugin folder, never calls a later abcd newer. driveRunningRelease answers no release whenever the self-update target carries a refusal (internal/surface/cli/drain_drive_newer.go:133-139), although such a target still names its version. The grey line then says only that the file has changed.
