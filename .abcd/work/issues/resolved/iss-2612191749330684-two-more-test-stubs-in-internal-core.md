---
schema_version: 1
id: "iss-2612191749330684"
slug: "two-more-test-stubs-in-internal-core"
severity: "minor"
category: "tech-debt"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/preflightscans_test.go"
remedy: "Resolve the real git and tar the stubs exec from fixed system paths, or from the child's own rebuilt PATH minus the stub directory, never from the test process's PATH, and correct the wording in iss-2612191745133406's resolution."
resolution: "The git and tar stubs resolve their tool through one helper that accepts only a compiled binary, from the PATH entry or /usr/bin and /bin, so a host wrapper script that walks PATH cannot loop with the stub; the rm stub goes through the same helper."
impact: internal
resolved_by:
  commit: "a9944f0bbe"
---

Two more test stubs in internal/core/lint/preflightscans_test.go resolve a real tool through exec.LookPath on the test's own PATH and exec it from a child whose PATH is rebuilt without that directory: the git re-exec wrapper (about lines 213-225) and the tar stub (about lines 1149-1153). If a host ever puts a PATH wrapper in front of git or tar, as one now does for rm on this machine, the wrapper re-runs the first git or tar on the child's PATH, which is the stub, and the two exec each other forever, as iss-2612191745133406 found for the rm stub. Nothing loops today. Also, iss-2612191745133406's text says both tests hung forever; only TestVulncheckFinishedIsNotEndedByASignalInItsCleanup did, the other case was ended by its 5-minute guard.
