---
schema_version: 1
id: "iss-2611101319460145"
slug: "the-narrow-gate-runs-only-go-test-so-the"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "autonomous run of 7 Nov 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_narrow.go"
remedy: "Add a narrow form that runs the text and docs gates over the changed files only, in seconds; a test runs it on a change holding a curly apostrophe and finds it refused."
---

The narrow gate runs only go test, so the text and docs gates first see a lane's change at precheck. On 9 Nov a lane's narrow gate passed after 33 minutes, and make precheck then failed on two text rules in the change, a spelled-out home folder in a fixture and a curly apostrophe in a regular expression, costing a second precheck.

## Note, 24 December 2026, fifteenth round

`go vet` and `go build` of a few named packages wait as whole runs: one `go vet` of three packages waited 21 minutes (reported). A narrow run is `go test` alone (`IsNarrowCommand` in internal/core/machineload/narrow.go). Asked for as well: the narrow form takes `go vet` and `go build` of up to three named packages. Test, failing first: `go vet` of two named packages counts as narrow, and of a pattern does not.
