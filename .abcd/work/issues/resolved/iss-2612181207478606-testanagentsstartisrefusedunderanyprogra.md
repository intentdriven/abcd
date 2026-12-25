---
schema_version: 1
id: "iss-2612181207478606"
slug: "testanagentsstartisrefusedunderanyprogra"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "nightly CI 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_test.go"
remedy: "build ./cmd/abcd once with the same flags and caches, untimed, before the timed go run, so go run only links"
resolution: "A flags change fixed it (iss-2612191014369569): go run was given -trimpath on its own line, while the build the test makes took the flags of the caller, of which the macOS suite sets none. go run now takes the GOFLAGS of the caller and names no flag of its own, so it reuses that build and only links."
impact: internal
---

TestAnAgentsStartIsRefusedUnderAnyProgramName/go_run failed the 18 Dec nightly macOS run: go run compiles ./cmd/abcd before the program starts, and the macOS suite, a reusable workflow, does not inherit ci.yml's GOFLAGS=-trimpath, so the test's own prebuilt binary was built without -trimpath and shared no cache with go run's -trimpath build; the compile outlasted the 120s deadline the test gives the program to end.
