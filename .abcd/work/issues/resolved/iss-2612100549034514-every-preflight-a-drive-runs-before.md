---
schema_version: 1
id: "iss-2612100549034514"
slug: "every-preflight-a-drive-runs-before"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/recordsonly_test.go"
remedy: "Have every test that runs scripts/records-only.sh, or a preflight that does, clear ABCD_RECORDS_ONLY_BASE from the environment it inherits unless the test sets it itself, with a test run under an inherited value that fails before the change."
resolution: "gittest.Env leaves an inherited ABCD_RECORDS_ONLY_BASE out of every fixture's environment, so the records-only tests read the fixture's own origin under a drive's preflight"
impact: internal
resolved_by:
  commit: "68f6450c2"
---

Every preflight a drive runs before landing fails, so a drive lands nothing: the drive exports ABCD_RECORDS_ONLY_BASE (origin's default-branch tip) into the whole preflight, and the records-only tests in internal/core/lint and the reuse-measure test inherit it into the temporary repositories they build, where that commit does not exist, so the script answers that the given base could not be used and the tests fail. On the drive of 9 to 10 December two lanes reached landing, each preflight failed three times on these tests, and both were handed back as stuck after about eight hours with nothing landed.
