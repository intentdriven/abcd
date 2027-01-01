---
schema_version: 1
id: "iss-2612311745024184"
slug: "tests-fail-under-a-private-umask"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/fsutil/fsutil_test.go"
remedy: "Set umask 022 in TestMain of those four packages, as pinTestUmask does in internal/core/ahoy. Test: the four packages pass when the shell's umask is 077."
---

Tests fail for a contributor whose umask is 077, who then cannot pass preflight. TestEnsureRealDirCreatesAtThePermGiven (internal/fsutil), TestWriteFileAtomicPreserveModeInRootKeepsTheExistingMode (internal/fsutil) and TestAGoRootFileChangedAfterTheReadingIsRefused (internal/core/runner) each fail under that mask and pass under 022; the last changes a file to the mode it already has. internal/core/ahoy and internal/surface/cli pin the mask with pinTestUmask; internal/fsutil, internal/core/site, internal/core/runner and internal/core/ahoy/worktree do not.
