---
schema_version: 1
id: "iss-2612231343047621"
slug: "between-the-pull-request-that-rolls-a"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "walking a release cut in a project that is not abcd's own"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/derive.go"
remedy: "Where the repository has no tag at all and the changelog holds one dated heading, refuse as release-in-flight and name the version whose tag is missing."
---

Between the pull request that rolls a project's first changelog section and the tag of that release, the cut refuses as no-release-tag and advises which earlier commit to tag, though a release is in flight and the tag it waits for is that release's own.
