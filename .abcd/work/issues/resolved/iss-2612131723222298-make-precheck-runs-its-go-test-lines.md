---
schema_version: 1
id: "iss-2612131723222298"
slug: "make-precheck-runs-its-go-test-lines"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "follow-up release session, 13 Dec, with a local model server running"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Run every go test line of make precheck through abcd implement load --wait --narrow, as preflight's audit lines already are through cmd/precheck-audits, so a precheck waits beside a running preflight instead of adding to the load, and keep it unqueued behind preflights; a test holds that no go test line in the precheck target runs outside the gate, watched fail first."
resolution: "make precheck runs its test lines through cmd/precheck-audits -gated and its eval lanes through PRECHECK_GATE, each a narrow run at abcd implement load --wait --narrow; a run the gate ends without a verdict fails precheck; TestPrecheckRunsNoTestOutsideTheNarrowGate holds it"
impact: internal
resolved_by:
  commit: "4b602e6fe7707bcab1c7c2054559fd26226bf743"
---

make precheck runs its go test lines outside the load gate. Its premise, from iss-2610230016523625, was that precheck is cheap enough to need no gate, but it tests about eighteen audit packages in full, the named tests of the long packages, the precheck-audits choices, smoke and the cold-reading eval lane. On 13 Dec, while a local model server and another account's test runs held the machine, several sessions' builders ran precheck at once beside a gated preflight; the gate could only name them as go test runs outside it while it held its own queue at a limit of 32, and the one-minute load reached 238 on sixteen cores, past the 85 that went with the 6 Dec reboots. A gate that the commonest test command bypasses protects the machine only from the runs that already wait.
