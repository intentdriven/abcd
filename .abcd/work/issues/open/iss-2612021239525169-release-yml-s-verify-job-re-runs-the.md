---
schema_version: 1
id: "iss-2612021239525169"
slug: "release-yml-s-verify-job-re-runs-the"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "weekly release cut preparation, 2026-12-02"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Measure the release run after the macOS shard split lands; if verify is then the long pole, let it stand on a successful merge-queue ci run for the same commit, and run in full whenever no such run is found"
---

release.yml's verify job re-runs the whole Linux suite on the exact commit the release PR's merge-queue ci run has just tested: in every cut measured from v0.16.0 to v0.18.0 both runs had the same head commit, so the same tree. verify takes a median of 56 minutes. While the macOS shards are the long pole it costs only runner time, but once the slowest shard is split it is the release run's critical path.
