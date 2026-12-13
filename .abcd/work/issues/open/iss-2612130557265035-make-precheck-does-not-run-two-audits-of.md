---
schema_version: 1
id: "iss-2612130557265035"
slug: "make-precheck-does-not-run-two-audits-of"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "process notes 11 to 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Add both tests to precheck's audit run of internal/surface/cli now (PRECHECK_AUDIT_TESTS or the cmd/precheck-audits list), so a branch fails in minutes, and drop the names once iss-2610230048490215's mark selects them."
---

make precheck does not run two audits of internal/surface/cli's own source, TestExitErrorIsBuiltOnlyThroughItsConstructors and TestRaisedByIsWhatTheVerbsRaise, since neither name holds a word of PRECHECK_AUDIT_TESTS. On 12 Dec the autoscope-1211 and connect-1211 branches each passed precheck and then lost an hour-long preflight race stage to them. iss-2610230048490215 holds the general fix, choosing audits by a mark rather than a word; these two are missed today.
