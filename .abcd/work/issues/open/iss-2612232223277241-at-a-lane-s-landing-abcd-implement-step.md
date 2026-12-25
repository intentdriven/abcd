---
schema_version: 1
id: "iss-2612232223277241"
slug: "at-a-lane-s-landing-abcd-implement-step"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/step_summary.go"
remedy: "Give `StepResult` its existing private note as a `note` field in `--json`, print its first clause as the fact in the summary and the whole of it under `--full`. Keep `Nothing moved` for a step that did nothing. Test first: a landing step that pushes prints the push and never `Nothing moved`."
---

At a lane's landing, `abcd implement step` pushes the build branch to origin and announces it, then prints `Nothing moved`. It prints the same after `--preflight-failed <log>`, which has just opened a fix round for more agents. The summary knows a finished stage, a wait and a hand-back; every other result falls to that sentence (`internal/surface/cli/step_summary.go:70`). The loop does keep a note of what such a step did, and `abcd drain --drive` shows it, but the summary, `--full` and `--json` leave it out. `abcd implement status` has the true line. The same summary also leaves out what the automatic sweep removed (iss-2612231851227959). Nothing is lost, but you are told that nothing happened when something left your computer. In releases since v0.19.0. Seen in two small repositories, with the remote's branches listed before and after.
