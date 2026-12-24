---
schema_version: 1
id: "iss-2612231715566689"
slug: "a-handed-back-plan-run-needs-a-new"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/autoplan.go"
remedy: "Start a fresh run when the draft has changed since the handed-back one, or have build say the way out, and have the readiness gate or the plan review flag a dependency or a step needing a person that only the text names."
---

An unattended plan run cannot be taken up again after a hand-back, and its gate does not see a block that only the text names. Seen on the other account on 23 December 2026, beside iss-2612231247432286 (the findings go to the person with the facilitator on auto). A hand-back ends the run: a further `abcd build` with `--auto-plan` in the same checkout resumes the handed-back run instead of starting afresh, because a run that is not complete is resumed (`internal/core/implement/loop/loop.go`). The way out abcd names is to remove the run's directory by hand, in the words of a later refusal; sessions made a new worktree for each round instead, five worktrees for two drafts that day (counted), about 5 minutes each time (estimate). And `abcd intent ready` said ready for a draft that needs another intent which is not yet planned, and said nothing of a draft that counted on the run waiting for a person's live check, where a hand-back ends the run: neither block was a declared link, so a reader or a design review found them (about 5 minutes, and a wasted plan run if missed, estimate). iss-2609240227236354 is the neighbour on prerequisites the gate has no edge for. Any project that plans without a person at hand has the same.
