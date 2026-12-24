---
schema_version: 1
id: "iss-2612240110479411"
slug: "no-test-runs-a-launch-that-is-refused"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "Add a test that launches a local cell with a cap of 4 on a launcher pinned to four cores and finds it refused, with nothing started; the same for the judges."
---

No test runs a launch that is refused because the machine has too few cores. The refusal itself, a load cap not below the machine's cores, is tested on the slot in `internal/core/matrix/localserver_test.go`, but the two places that build the slot with the machine's count, in `launch.go` and `judge.go`, have no such test (read in the code). On GitHub's four-core Linux machine four tests met that refusal with a cap of 4 and failed, and the repair pins the count in the test launcher. This is about abcd's own tests.
