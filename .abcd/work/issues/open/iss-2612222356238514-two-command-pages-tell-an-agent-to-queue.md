---
schema_version: 1
id: "iss-2612222356238514"
slug: "two-command-pages-tell-an-agent-to-queue"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/guard.md"
remedy: "Add --act <class> to the worked form in commands/guard.md and --act decision-review to the one in commands/decide.md, and correct the wording in internal/core/intent/startcheck.go. To stop them drifting again, have a test compare every worked mode queue form in the command pages with the example the binary holds in internal/core/surface/next.go."
---

Two command pages tell an agent to queue a step for the person's return with a command that abcd refuses. commands/guard.md and commands/decide.md give abcd mode queue with only the step, but since b629292f5e the command needs --act and a class whenever the technical facilitator is on auto, as in this repository. The agent gets exit 2 and nothing is queued. The refusal names the missing flag, so the usual cost is one wasted call. The start check for an intent (intent/startcheck.go) has the same wording.
