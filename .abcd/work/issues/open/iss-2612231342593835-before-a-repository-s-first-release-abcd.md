---
schema_version: 1
id: "iss-2612231342593835"
slug: "before-a-repository-s-first-release-abcd"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "walking a release cut in a project that is not abcd's own"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/dryrun.go"
remedy: "Where the changelog names no release and the repository has no release tag, give an empty retention plan that says nothing has been published; keep the refusal for a version that is present and not strict SemVer."
---

Before a repository's first release, abcd launch --dry-run lists 'retention refused: published version is not strict SemVer' under would_refuse_on. No version has been published, so there is nothing to prune and nothing to refuse. Met walking a new binary project with no release tag; computeRetentionForReport reads the empty published version as a bad one.

Added 23 December 2026: the same line, that retention is refused because the published version is not strict SemVer, also shows in a project that has a release tag (v0.3.0) and the changelog abcd launch scaffold wrote. A repair for a repository without a release tag alone would leave this case. Seen in a small npm project.
