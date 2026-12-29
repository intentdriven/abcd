---
schema_version: 1
id: "iss-2612280836595350"
slug: "archive-verify-passes-uncommitted-bytes"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/archive.go"
remedy: "Under --verify, also refuse and remove the archive when a payload file differs from the commit, by the check launch ship makes (launch.DirtyPayloadFiles), which leaves the workflow's outputs outside the payload alone; test first with a previous-release pin and a changed payload file, then say so in the help, the command page and the launch chapter."
---

Run locally with the catalog pin on the previous release, launch archive --verify passes and writes an archive holding uncommitted payload bytes: --verify leaves the dirty-tree gate of the render out, the render copies the payload from the working tree, and the pin check compares no digest where the pin names the previous release. Read in the code on 28 December 2026 (internal/surface/cli/archive.go, internal/core/launch/gates.go, VerifyReleasePin in internal/core/launch/archive.go), not run. The release workflow is not affected, as read in release.yml: both its runs of the command render a fresh checkout of the released commit, and in the release job the step just before that run refuses binaries built from a modified tree. What is left is a local proof before the tag that passes on a tree the release will not build, and an archive in --out holding bytes no commit has.
