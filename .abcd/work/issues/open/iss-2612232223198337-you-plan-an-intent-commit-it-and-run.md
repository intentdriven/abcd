---
schema_version: 1
id: "iss-2612232223198337"
slug: "you-plan-an-intent-commit-it-and-run"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Before an intent's build reserves anything, `build next` included and `--auto-plan` excepted, check that origin's default branch, as just fetched, holds the intent in `planned/` and its spec in `open/`; if not, refuse and say to push the plan first. Treat an intent's run as over when no lane has work left, no pending step can still open and no discarded lane carries a hand-back. Test first: an unpushed plan is refused with nothing reserved; after a discard a new run starts."
---

You plan an intent, commit it and run `abcd build` before you push. abcd calls the intent ready, reserves it and opens a lane. The lane is cut from origin's default branch, which lacks the plan, so `abcd implement step` refuses and says to land the planning there first (`internal/core/implement/loop/brief.go:187`). After you push, the same refusal comes back, because the lane keeps its old starting point. If you then discard the lane, `implement step` says `Nothing moved` each time, and `abcd build` resumes the empty run, exit 0, with no next step. Removing the run's folder, `.abcd/.work.local/run/<run-id>`, frees the intent. `commands/implement.md` names that step; the commands do not print it here. No agent has run by then and no work is lost. The refusal is in releases since v0.11.1, the empty run on this path since v0.17.1. Seen in small test repositories with a spec of one step.

Added 24 December 2026: Check the plan on the branch the lane will be cut from: `origin`'s default branch after a fetch, or without `origin` the local one, where the advice is to commit, not to push. After a failed fetch say so and go on, as `readIssueLedger` does. Do not check `--trial`. Tests: no remote, a failed fetch, a trial.
