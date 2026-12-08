---
id: dcn-2612071615588920
slug: deferred-the-wait-line-s-harness-file
date: 2026-12-07
on_auto: true
---
2026-12-07 — Deferred: the wait line's harness file name reads 'an error' whenever the file's name holds a dot (a versioned file such as 2.1.337), because onHarnessFile renders it through safeWord, which admits no dot; seen in the drive log of 7 Dec beside iss-2612071552382466. It is wording only, outside both issues this change fixes, and widening the shared safeWord touches nineteen callers that need their own review, so it is left for a change of its own. Reverse by giving onHarnessFile in internal/core/runner/wall.go a renderer that admits dots.
