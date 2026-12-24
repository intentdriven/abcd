---
schema_version: 1
id: "iss-2612230855430186"
slug: "abcd-disembark-pack-copies-a-decision"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/plan.go"
remedy: "Keep copying them, as dcn-2612230855301874 rules, and make it visible: disembark plan and disembark pack count the ignored records and name each one on the screen. commands/disembark.md has the agent run the plan first and, where the list is not empty, show it to the person and wait before it packs. The pack's _provenance.json holds the count alone, since the names would tell a receiver which records were kept out of git. Quoted text in the graveyard counts as carried. Say on the page how to leave one out: move it out of the record folder. Once a release holds the fix, set the advisory's patched version to it. Test: a pack of a repository with one ignored, untracked spec names that spec and counts one; a tracked spec that also matches an ignore rule is not counted; a repository that ignores its whole .abcd folder still packs its records."
---

abcd disembark pack copies a decision, issue, intent or spec that git ignores into the lifeboat and does not say so, and abcd embark can then write it into another repository. copyRecord in internal/core/lifeboat/plan.go never asks whether git ignores the file; only the scan of the source tree does. commands/disembark.md says that records are copied whether or not git ignores them, while the changelog of v0.6.7 says a packed lifeboat cannot carry work kept out of git. A person who relies on the second learns nothing from the run. It needs an ignored file inside a record folder. Found by reading the code. The published advisory GHSA-2pc2-8vcx-j223 holds a reproduction, and no release holds a change. Related: iss-2608261206491486 corrected the page in August and left the code as it was.

The fault would not exist without abcd: packing a lifeboat is abcd's own act.
