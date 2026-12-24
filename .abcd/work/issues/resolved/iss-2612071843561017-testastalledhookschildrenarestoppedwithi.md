---
schema_version: 1
id: "iss-2612071843561017"
slug: "testastalledhookschildrenarestoppedwithi"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "preflight of driveclose-1207"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/pickgit_descendants_unix_test.go"
remedy: "Give the hook time to record itself before the stop can land: have the hook write its pgid and child pid before anything else and signal readiness, and start the one-second deadline only once that signal is seen, or raise the forced timeout in this test so a loaded machine still lets the hook's first lines run"
resolution: "The test judges only a stop that came after the hook recorded its group and child, relaunching under a longer deadline otherwise, and its child writes on the test's word once the stop has returned."
impact: internal
---

TestAStalledHooksChildrenAreStoppedWithIt failed once inside a whole preflight: the hook's pgid file was empty or missing when the test read it, so the hook's process group read empty. The test forces a one-second commit timeout and reads the file only after that stop, so under load the stop can kill the hook before its first line writes the file; the child pid file read just after it shares the same race. It passed three of three runs alone through the narrow load gate.
