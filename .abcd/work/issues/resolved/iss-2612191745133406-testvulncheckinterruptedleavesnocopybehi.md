---
schema_version: 1
id: "iss-2612191745133406"
slug: "testvulncheckinterruptedleavesnocopybehi"
severity: "major"
category: "observation"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/preflightscans_test.go"
remedy: "resolve the real rm from /bin/rm or /usr/bin/rm, the script's own PATH, not the test process's"
resolution: "stubRmThatHangsUpItsParent now execs /bin/rm or /usr/bin/rm instead of exec.LookPath(rm), so a host rm wrapper cannot loop through the stub"
impact: internal
---

TestVulncheckInterruptedLeavesNoCopyBehind (HUP again case) and TestVulncheckFinishedIsNotEndedByASignalInItsCleanup hang forever when the host puts an rm wrapper first on PATH: stubRmThatHangsUpItsParent resolved rm with exec.LookPath on the test process's PATH, got Claude Code's rm guard, which on finding itself absent from the script's PATH execs the first rm there, the stub, which execs the guard again, an endless exec loop that holds the scan open
