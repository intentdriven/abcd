---
schema_version: 1
id: "iss-2612181216083982"
slug: "the-macos-suite-github-workflows"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "diagnosis of the 18 Dec nightly"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/macos-suite.yml"
remedy: "set GOFLAGS: -trimpath in macos-suite.yml's own env, beside ABCD_CI_WATCHDOG_MARGIN_MINUTES, and extend the test that holds the two workflows' margin to one value to hold GOFLAGS the same way"
---

The macOS suite (.github/workflows/macos-suite.yml), a reusable workflow ci.yml and release.yml call, does not inherit ci.yml's workflow-level GOFLAGS=-trimpath, which ci.yml says exists so every job saves and restores one form of the build cache and the local gates judge the form of the tests CI runs. On macOS every go build and go test runs without -trimpath: the shards build a different cache from the ubuntu jobs, and a test that then ran go run with -trimpath found nothing cached on the 18 Dec nightly (that test was fixed under iss-2612191014369569 and now takes the caller's flags).
