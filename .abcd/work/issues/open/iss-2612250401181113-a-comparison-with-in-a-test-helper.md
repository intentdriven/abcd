---
schema_version: 1
id: "iss-2612250401181113"
slug: "a-comparison-with-in-a-test-helper"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/testhome_test.go"
remedy: "Write the check as rel == \".\" || !filepath.IsLocal(rel) and take both loop entries out of notAudits. Test: TestPrecheckRunsEveryAuditNamedTest passes without them."
---

A comparison with ".." in a test helper counts as a climb for the audit search, so two loop tests are listed as not being audits. ownHome in internal/core/implement/loop/testhome_test.go compares a relative path with "..", and notAudits in cmd/precheck-audits/main.go therefore holds two entries for that package, one of which describes only one of the cases its test covers.
