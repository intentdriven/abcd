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
resolution: "abcd embark now stops the write, in the plan and again under the locks, when an intent, spec, issue, decision record or minted-id ADR would be created under an id the target holds under another path, or the lifeboat carries twice; any other shared ADR number is reported and unpacks. The advisory's patched version is set once a release holds this."
impact: fix
resolved_by:
  commit: "ea68e151c2"
---

abcd embark can write a second record with an id the target repository already holds, and report no conflict. The plan in internal/core/lifeboat/embark.go compares target paths only, so a spec or an intent with the same id under another file name counts as new. Looking the id up afterwards returns the first file found and does not say there are two, so it can return the unpacked record in place of the target's own. A build then stops after its start, as the advisory says, and no agent is given the other text while the target's own record is the only committed one. The record linter refuses the pair later, but only where the target runs it. Found by reading the code. The published advisory GHSA-43w6-j3qv-9c2h holds a reproduction, and no release holds a fix. Related: iss-2608270500193735 covered paths that differ only in case.

The fault would not exist without abcd: unpacking a lifeboat is abcd's own act.

Added 23 December 2026: ordinary use reaches this too, under the same file name. You unpack a lifeboat, resolve one of its issues with `abcd capture resolve`, and unpack the same lifeboat again. The probe lists no conflict, because `classifyEmbark` (`internal/core/lifeboat/embark.go:472`) compares the file with the one at the same path and does not look for the id elsewhere. `abcd embark from` writes the issue back into `open/`, exit 0. From then on `abcd capture`, `abcd capture list` and `abcd <id>` exit 1 with `duplicate issue id`. The message names both files and says to move or remove one, which works; new issues can still be filed. A draft intent that moved to `planned/` comes back into `drafts/` the same way, and `abcd intent` counts both without a word. `abcd lint` reports neither. `commands/embark.md` calls a re-run over an already-embarked target a clean no-op; that holds only while no record has changed its folder. Seen in one small repository. For the repair: look for the id in every status folder of its family, not only under another file name, and correct the sentence on the re-run in `commands/embark.md`. Do not make a shared number of a decision a conflict: nearly every project has a `0001`, so the whole unpacking would be refused. Report it and go on. Test first: resolve an unpacked issue and unpack again; it is a conflict and nothing is written. Unpack a project with a decision `0001` into one that has its own; it still lands.

Added 24 December 2026, from a comparison of all the open records with each other: Read the remedy line together with the added text: a shared decision number must not stop the unpacking. Report it and go on. The stopping conflict is for intents, specs and issues. Test that a project with a decision `0001` still lands in one that has its own. No build order with iss-2612232247368712 is needed; that record only changes which decisions are packed.
