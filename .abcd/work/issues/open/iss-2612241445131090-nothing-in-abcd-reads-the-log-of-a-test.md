---
schema_version: 1
id: "iss-2612241445131090"
slug: "nothing-in-abcd-reads-the-log-of-a-test"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
related_issues: ["iss-2612240244553266", "iss-2612240539238040"]
remedy: "Let `abcd implement load` read the log of the run it gates, for Go the `go test -json` output, and print on request, while the run goes on and after it, the failed tests, the tests still running and the skipped ones with their reasons. A test feeds a log holding one of each and reads all three. Build this and the two linked records on one reader of the log."
---

Nothing in abcd reads the log of a test run. To see the failed tests of a run still going, the tests begun and not ended (which tells a slow package from a stuck one) and the tests that skipped, with their reasons, one session wrote three scripts that read `go test -json` output, and used each within the hour (24 December 2026). Any project whose test runner writes a machine-readable log has the same.
