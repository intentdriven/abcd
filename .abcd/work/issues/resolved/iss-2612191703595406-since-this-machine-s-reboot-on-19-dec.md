---
schema_version: 1
id: "iss-2612191703595406"
slug: "since-this-machine-s-reboot-on-19-dec"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/preflightscans_test.go"
remedy: "Find what the interrupted scan waits on after the hangup (the FIFO reader, the rm stub's signal, a child left in the process group), fix the script or the test so the scan ends on a hangup in any machine state, and prove it with the test passing here and in CI."
resolution: "The rm stub in the signal tests ran the first rm on PATH, a host rm-guard wrapper that walks PATH for the next rm and so re-entered the stub forever; the stub now runs /bin/rm by path."
impact: internal
resolved_by:
  commit: "b3a11f9c662263a7ed4ee7ae91b5cc9c07cf5ecb"
---

Since this machine's reboot on 19 Dec, TestVulncheckInterruptedLeavesNoCopyBehind in internal/core/lint hangs on a macOS 27.2.1 development machine in every checkout, origin/main included: the case that sends a hangup and again as the removals start reports that the interrupted scan did not end after 300 seconds, and the package then times out, with TestVulncheckFinishedIsNotEndedByASignalInItsCleanup also left running. The same test passed in this machine's preflights on 18 Dec and no OS or shell update was installed, so some state the test or the scan script depends on differs after the reboot. Every preflight on this account fails on it, so nothing can land from here.
