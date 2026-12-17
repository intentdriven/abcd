---
schema_version: 1
id: "iss-2612170911516772"
slug: "the-release-tag-waits-on-the-macos-suite"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 v0.19.1 cut timing comparison with the person"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Dispatch the macOS shards on the cut branch as soon as its preflight passes, and let the tag job accept a passing shard run on the same tree, so the shards run while the pull request waits rather than after."
refines: [iss-2612021244212147, iss-2610161639025702]
---

The release tag waits on the macOS suite shards, which start only once the release pull request enters the merge queue; on 17 Dec the v0.19.1 tag waited on one slow shard after every other check had passed.
