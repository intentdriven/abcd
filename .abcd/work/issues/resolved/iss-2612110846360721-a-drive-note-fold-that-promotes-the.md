---
schema_version: 1
id: "iss-2612110846360721"
slug: "a-drive-note-fold-that-promotes-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "Sonnet ruthless review of handback-1210 at 3fa6aae, 10 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain_notes.go"
remedy: "Write handed_back before the promote, or in the same write, or let the retry accept a record whose only difference from origin's is the promote; add a test that fails between the two writes."
resolution: "The ordering this record describes is gone: since a724640d62 a drain promotes nothing, and foldHandBackNote only routes the hand-back or writes its handed_back line, so no promote can be left without the mark. Found while reviewing the commits of 7 to 20 December 2026."
impact: internal
resolved_by:
  commit: "a724640d62"
---

A drive note fold that promotes the issue to an intent draft and then fails to write handed_back is never completed by a later drain. In foldHandBackNote the promote runs first and markHandedBack second (drain_notes.go, about lines 721-733); after the promote the checkout's record no longer matches origin's, so the take-in gate (about lines 671-684, via notHeldAsOrigin) keeps the note silently, the refusal text's promise that the note is taken in then (about lines 766-769) does not hold, and the need is lost when the note is cleared.
