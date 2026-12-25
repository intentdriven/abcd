---
schema_version: 1
id: "iss-2612240537569458"
slug: "a-person-who-runs-abcd-experiment-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/lanes.go"
remedy: "Let the checks of one run take turns: one lock around `scoreByAbcd` in `one` (`launch.go`), taken before the check's 30 minutes start; a stop ends the wait. Give the spending hold back before it (iss-2612222350445870), or other paid tries wait longer. Say in `commands/experiment.md` and `commands/lab.md` that a builder's own test run can still disturb a check. Test, failing first: two lanes with stand-in runners and a check that fails where a marker file exists, else makes it, waits and removes it; both tries pass."
---

A person who runs `abcd experiment` with builders on two providers, or on one provider and a local model, can get a wrong pass count. Each provider has a lane and the local models share one; each lane runs the repository's check as soon as its try ends (`laneRun.run`, `scoreByAbcd`). Nothing makes one check wait for another. Where the check uses something that exists only once, such as a fixed port, a local test database or a fixed file in the home folder, the second check can fail, or can test the first try's server. abcd records the result as the model's. A builder that runs the same tests in its own session can disturb a check too. The end screen names the exit status and the folder of the output, not that another check was running, and no page says that checks can overlap. With all builders on one provider, or all local, checks never overlap. Read in the code; not run; how often it happens is not known.
