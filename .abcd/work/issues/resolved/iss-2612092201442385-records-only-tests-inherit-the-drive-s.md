---
schema_version: 1
id: "iss-2612092201442385"
slug: "records-only-tests-inherit-the-drive-s"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "abcd drain --drive run-2612091013019824"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/recordsonly_test.go"
remedy: "recordsOnlyEnv takes every variable records-only.sh reads (ABCD_RECORDS_ONLY_BASE) out of r.Env() before it appends the case's own env, with a regression test that sets the variable through t.Setenv and asserts the helper ignores it; then check the other tests that run a script or the binary with the parent environment for a variable the drive sets for its preflight."
resolution: "the records-only test helpers (recordsOnlyEnv in internal/core/lint, receiptScript in cmd/reuse-measure, withoutPreflightEnv in internal/surface/cli's pre-push tests) take an inherited ABCD_RECORDS_ONLY_BASE out of the environment before adding a case's own, and each package has a test run under a base no fixture holds"
impact: internal
---

abcd drain --drive runs a lane's make preflight with ABCD_RECORDS_ONLY_BASE set to origin's tip (internal/surface/cli/drain_drive.go, recordsOnlyBaseEnv). The records-only tests in internal/core/lint/recordsonly_test.go run scripts/records-only.sh with slices.Concat(r.Env(), env), and r.Env() is the parent environment minus git's variables, so the drive's value reaches every case: the script finds that commit absent from the fixture repository and answers 'full run: the given base (ABCD_RECORDS_ONLY_BASE) could not be used: <sha> is not a commit present here'. TestRecordsOnlyClassifiesARecordTierChange, TestRecordsOnlyRunsEverythingElseInFull, TestRecordsOnlyDiffsAgainstOriginsDefaultBranch, TestRecordsOnlyTakesTheBaseItIsGiven and TestRecordsOnlyKeepsControlBytesOffTheTerminal fail, so any drive lane whose preflight reruns internal/core/lint is handed back as stuck (seen on run-2612091013019824, lane iss-2610262031080269).
