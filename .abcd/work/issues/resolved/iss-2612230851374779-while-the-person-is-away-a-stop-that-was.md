---
schema_version: 1
id: "iss-2612230851374779"
slug: "while-the-person-is-away-a-stop-that-was"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/judge.go"
remedy: "When a later hold turns a row 3 allow into a block, restore the wake count to its value for that check before the addition, in one helper both holds use. Test: a row 3 verdict followed by either hold leaves the count unchanged."
resolution: "A hold made after the verdict now counts one block in one place (heldAfterAll), records no stop and takes back the wake that the release in the same check counted"
impact: fix
---

While the person is away, a stop that was blocked still counts as one of the two wakes allowed without movement, so a later real wake is refused one stop early. In internal/core/autonomy/judge.go, row 3 allows the stop and adds one to the wake count. JudgeFindings (findings_hold.go) or JudgeChecklist (checklist_behind.go) can then turn that allow into a block, but neither puts the count back, and the raised count is saved. It needs such a stop to coincide with a new findings entry or a newly behind branch, with capped work owed that is not live. Found by reading the code; no test covers it. Related: spc-2610180914469489 counts only allowed stops.
