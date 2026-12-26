---
schema_version: 1
id: "iss-2612250846232204"
slug: "a-line-that-sets-env-before-a-project-s"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reading of the guard repairs of 24 and 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/guard.go"
remedy: "The Gradle wrapper and the downloading Maven wrapper are each held twice, so both causes have to go. First build the repair of iss-2612232027343666, whose note of 23 December covers a catch-all `case` arm; a `/*)` arm is met here as well. Then, in `agent-launch-claude-config-env`, and only where the program a wrapper starts is a guess, stop refusing for `ENV` when its value names no file. Look the value up as a shell would, a bare name too, from the folder the line starts in and from the folder of the wrapper. Keep refusing where such a file exists, where the text writes one, and where the value is not fixed. Where the line or the script names the agent, every value of `ENV` stays refused; the other names of that rule are unchanged. Test, after the first repair: the lines above, with both wrappers, refused today and allowed after; still refused, `ENV=./setup.sh` before the same wrapper in a project that holds that file, `ENV=production` in a project that holds a file `production`, and `ENV=production claude -p x`."
decision_needed: "Where `ENV` is set before a project's own wrapper and its value names no file, may the guard disregard it?"
blocked_by: [iss-2612232027343666]
---

The guard refuses a project's build wrapper when the line sets `ENV` first. `abcd guard hook` refuses `ENV=production ./gradlew test` and `export ENV=production && ./gradlew test` as `script-runs-hazard`, under `agent-launch-claude-config-env`, and both forms with `./mvnw` likewise, while `./gradlew test` and `./mvnw test` are allowed. `ENV` is a common name for a deployment stage, neither line starts a coding agent, and yet the refusal is about starting one. The Gradle wrapper and the Maven wrapper 3.3.4 that downloads Maven are each held by two causes: a `case` arm (`/*)` in one, `*)` in the other), which is iss-2612232027343666, and the script's running of a command whose program name comes from a variable. Copies with those arms rewritten are still refused, for the second cause. A Maven wrapper that starts a jar is held by the second cause, and its `case` statement taken alone is allowed. Judged as text on 25 December 2026 with a source build holding the default branch as it stood that morning; nothing was run.
