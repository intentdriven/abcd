---
schema_version: 1
id: "iss-2612251603236011"
slug: "a-test-that-gives-a-temporary-folder-as"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load_standin_test.go"
remedy: "gittest.GoTelemetryOff runs go telemetry off under the environment the test hands its go; the tests that need it call it, and an audit over every test file refuses a function that starts go under a temporary HOME without it"
resolution: "gittest.GoTelemetryOff switches Go's telemetry off under the environment a test hands its go. The tests found by reading that start go under a temporary HOME call it, and an audit over every test file refuses a function that does so without it. Neither catches a go the code under test starts under a home it empties itself, as a drive preflight does with its stage home (the September record is iss-2609092116378524)."
impact: internal
---

A test that gives the real go command, not a stub, a temporary HOME can fail in cleanup with directory not empty after every check has passed: in a fresh home the go command starts a telemetry child that may outlive it and writes there. TestTheStandInEnvKeepsWhatWasThere did so in a full run on 25 December, and the fault has struck several times since 24 December. The September repair (iss-2609092116378524) left no check, and the switch was then written by hand in more places, so each new test could bring the fault back. abcd could have prevented it with one shared helper in place of the hand-written copies and an audit over the test files that refuses a test starting go under a temporary HOME without it.
