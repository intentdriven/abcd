---
schema_version: 1
id: "iss-2612230855459243"
slug: "on-a-file-system-that-ignores-case-abcd"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/pack.go"
remedy: "Compare each part with fsutil.FoldPath, as resolveOutDir in internal/core/site/outdir.go does. Once a release holds the fix, set the advisory's patched version to it. Test: with the package's case-folding predicate forced on, a pack into .GIT/refs/tags gets the .git refusal and creates nothing; a pack into an ordinary folder outside the source still succeeds."
---

On a file system that ignores case, abcd disembark pack accepts a destination inside a repository's .git folder when the path spells it in another case, such as .GIT/refs/tags. The check in internal/core/lifeboat/pack.go compares each part of the path with .git exactly, and the resolved path keeps the caller's spelling. The correct spelling is refused. The person has to type such a path themselves, so harm is unlikely. Found by reading the code. The published advisory GHSA-cmrg-6mhc-j3mc holds a reproduction, and no release holds a fix.

The fault would not exist without abcd: the pack, and its refusal of a .git folder, are abcd's own.
