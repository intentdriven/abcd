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
remedy: "Have the test wait, with a bounded poll, until the hook has written its pgid file before reading it, instead of reading it once after a fixed delay"
---

TestAStalledHooksChildrenAreStoppedWithIt failed once inside a whole preflight because the hook's pgid file was not yet written when the test read it, so the hook's process group read empty; it passed three of three runs alone through the narrow load gate
