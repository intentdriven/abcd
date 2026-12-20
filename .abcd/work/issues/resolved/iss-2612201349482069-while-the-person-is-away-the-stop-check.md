---
schema_version: 1
id: "iss-2612201349482069"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run, 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
related_issues: [iss-2612030730221892]
remedy: "When the local head is ahead of the pull request's head and already contains the base tip, owe the push of that head (gated by its preflight as the preflight item is) instead of a conflict to resolve"
resolution: "A pull request the forge reports as conflicting is no longer owed a merge when the local branch head strictly descends from the pull request's head, holds the default branch's tip as last fetched (the reader's own defTip, as the hand-back uses), and is not pushed: the push of that head is owed as the ordinary unpushed item instead. The check tests ancestry only; the preflight and the forge judge whether the merge is clean, and after the push the forge judges again, so a base that moved since the fetch brings the conflict item back once the local head equals the pull request's head. The owed push is released by the existing excuses for an unpushed head: a whole test run of that head running in the branch's own worktree, or the load gate full; under --hold-pushes a queued step with a receipt also hands the push back, and the away record keeps a note with it, which 'abcd mode back' prints under the handed-back line: the forge reported the pull request conflicting, the default branch tip it was checked against by its short object name (to compare with the base the forge judged), and, secondary, when that ref last moved in the reflog. The note is bounded and cleaned of control and direction-changing characters when stored and again when printed. Before, the conflict item counted as not moving only while that head's preflight waited at a full load gate or ran outside the branch's own worktree, not always. Related: iss-2612030730221892 (a run in a detached worktree is not counted)."
impact: fix
resolved_by:
  commit: "70aab38b5e309109dfae1b23fbceb9739f7bf3c2"
---

While the person is away, the stop check owes a pull request the forge reports as conflicting (DIRTY) a merge and resolution even when the local branch head already holds the base tip, merged cleanly, and only the push is left, waiting on that head's preflight. It then counts the item as not moving and, after two wakes, refuses the turn's end, though the session cannot move it until the preflight ends. Seen on 20 Dec with a branch whose two merge bases made the forge's merge conflict while git's own merge was clean.
