---
schema_version: 1
id: "iss-2612030911418988"
slug: "the-pre-push-receipt-tests-read-the"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/githook_prepush_test.go"
remedy: "build every pre-push case's environment without an inherited ABCD_PREFLIGHT_CLOCK, so only a test that names its own clock has one"
resolution: "the pre-push cases build their environment without an inherited ABCD_PREFLIGHT_CLOCK; only mintTimed names one"
impact: fix
---

the pre-push receipt tests read the clock the outer make preflight exports, so on the records-only rule a fixture's minted receipt carries that run's time lines and TestPreflightReceiptNamesItsScope fails
