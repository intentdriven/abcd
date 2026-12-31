---
schema_version: 1
id: "iss-2612311754263585"
slug: "codex-profile-test-sets-up-a-home"
severity: "nitpick"
category: "tech-debt"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/codex_profile_test.go"
remedy: "Delete the four lines, or add the check they were meant to set up."
---

Four setup lines of the Codex profile test are never used: internal/core/runner/codex_profile_test.go:48-51 renders the profile again and writes a sign-in file under the first home, and nothing after them reads that home.
