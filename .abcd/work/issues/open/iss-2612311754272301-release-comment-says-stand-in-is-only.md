---
schema_version: 1
id: "iss-2612311754272301"
slug: "release-comment-says-stand-in-is-only"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/release.yml"
remedy: "Name the three cases in the workflow comment."
refines: [iss-2612170911516772]
---

A comment in the release workflow says an earlier run stands in only for a shard that could not run (.github/workflows/release.yml:362-363). The command it describes also stands a shard down before it starts, whenever an accepted run of the commit exists (cmd/ci-macos-standin/main.go:162-163), whether or not the shard could have run; its own header names a shard that stood down, got no machine or was cancelled before its tests (:20-21).
