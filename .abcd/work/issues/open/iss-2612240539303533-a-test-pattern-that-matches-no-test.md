---
schema_version: 1
id: "iss-2612240539303533"
slug: "a-test-pattern-that-matches-no-test"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Let the gate's small run say how many tests ran and refuse to call a run with none a pass. Refusing needs only go's `[no tests to run]` mark, as the full run's stages read it; the number of tests needs the test-by-test output and can follow. A test runs a pattern that matches nothing and reads a failure."
---

A test pattern that matches no test passes. `go test -run` with a pattern that no test name matches prints a warning and exits 0, and a gated run passes that on; on 24 December 2026 a builder reported a test as passed that had never run. The stages of a full run read go's `[no tests to run]` mark and keep such a package out of what they count (`internal/testreuse/report.go`); a gated small run reads nothing. Any project with tests behind the gate has the same.
