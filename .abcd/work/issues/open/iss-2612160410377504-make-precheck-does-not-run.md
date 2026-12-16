---
schema_version: 1
id: "iss-2612160410377504"
slug: "make-precheck-does-not-run"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "treeAuditGaps also names a test in the named packages that ranges over a whole registry (refusal codes, rules domains, guard rules) without matching PRECHECK_AUDIT_TESTS, with a fail-first case for TestRaisedByIsWhatTheVerbsRaise's shape"
---

Until this change, make precheck did not run TestRaisedByIsWhatTheVerbsRaise in internal/surface/cli, the audit that every refusal code has a probe raising it. A change adding five agents/held codes passed precheck and the builder's named tests, then failed its preflight there after the full unit stage, on 16 December (heldwatch-1214). TestPrecheckRunsEveryCommandTreeAudit did not flag the gap: it recognises tests that walk the command tree or are named for one set being another, and this test reads the refusal registry instead. This change adds the test's name to PRECHECK_AUDIT_TESTS; the class stays open: any other test that audits a registry wide (refusal codes, rule domains, guard rules) is invisible to the detector in the same way.
