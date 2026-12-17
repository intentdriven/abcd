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
remedy: "Dispatch the release workflow's macOS shards on the cut branch as soon as its preflight passes, and let the tag job accept a passing shard run whose commit's tree is the tagged commit's tree and whose workflow file is the default branch's. This reverses part of dcn-2611042202509334, the product thinker's ruling that each cut runs its own macOS suite on the commit it tags (held by TestReleaseMacOSShardsRunTheReleasedCommit), so the change waits for that ruling to be revisited."
refines: [iss-2612021244212147, iss-2610161639025702]
---

The release tag waits on the macOS suite shards, which run as jobs of the release workflow that the push to main starts after the release pull request has merged (the merge-queue run stands its macOS shards down); on 17 Dec the v0.19.1 tag waited on one slow shard after every other check had passed.
