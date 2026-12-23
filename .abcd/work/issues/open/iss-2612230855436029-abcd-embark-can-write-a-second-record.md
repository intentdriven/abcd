---
schema_version: 1
id: "iss-2612230855436029"
slug: "abcd-embark-can-write-a-second-record"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/embark.go"
remedy: "When the target already holds that id at a different path, record a conflict and write nothing, in the plan and again in the check made under the locks. Cover every record family that embark writes. Once a release holds the fix, set the advisory's patched version to it. Test: embarking spc-9-aaa.md beside spc-9-real.md lists a conflict and writes nothing; a draft intent beside a planned one with the same id does the same; the same bytes at the same path are still skipped as unchanged."
---

abcd embark can write a second record with an id the target repository already holds, and report no conflict. The plan in internal/core/lifeboat/embark.go compares target paths only, so a spec or an intent with the same id under another file name counts as new. Looking the id up afterwards returns the first file found and does not say there are two, so it can return the unpacked record in place of the target's own. A build then stops after its start, as the advisory says, and no agent is given the other text while the target's own record is the only committed one. The record linter refuses the pair later, but only where the target runs it. Found by reading the code. The published advisory GHSA-43w6-j3qv-9c2h holds a reproduction, and no release holds a fix. Related: iss-2608270500193735 covered paths that differ only in case.

The fault would not exist without abcd: unpacking a lifeboat is abcd's own act.
