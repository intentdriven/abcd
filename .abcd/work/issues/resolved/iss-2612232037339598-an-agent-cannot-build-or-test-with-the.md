---
schema_version: 1
id: "iss-2612232037339598"
slug: "an-agent-cannot-build-or-test-with-the"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/script.go"
remedy: "Let a project's own wrapper run, and keep refusing a script that spells out a dangerous command. One wrapper line raises several refusals, so repairing one frees nothing. The decision sets the rule and its limits. Say in the refusal that the guard cannot tell which program the script starts, and to start the tool itself; never to edit the script. Needs a recorded decision: it narrows decision 5 of adr-2610091150447054. Sail is refused for a second reason too, which needs its own repair. Test: a script for each cause, refused today, allowed after; `git push --force` in a wrapper stays refused."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: the releases since at least v0.18.2 refuse the same lines, so this cut makes nothing worse, and a refusal stops a command and lets none through. The guard allows `gradle test` and `mvn test`, which need the tool installed, and Gradle's own wrapper jar started with `java`. The repair makes the guard less strict about what it only guesses inside a script, which touches decision 5 of adr-2610091150447054. It is made with a decision, every table of refused lines and a review of its own, as the first work after the cut."
resolution: "A project's own wrapper runs, and a script that spells out a dangerous command is still refused (dcn-2612240114450264). Laravel Sail is still refused for a second reason, a line read as too long, which is repaired separately."
impact: fix
---

An agent cannot build or test with the wrapper a project carries. The guard (`abcd guard hook`) refuses `./gradlew test`, `./mvnw test` and `./vendor/bin/sail artisan test` each time. A wrapper keeps the program it starts in a variable; the guard cannot tell which program that is, supposes a dangerous one, and `scriptSignals` carries that guess out of the script as a block. The refusal names something unrelated, such as `abcd update` or starting codex, and its advice, to spell the program's name, means editing a generated file. Seen with the wrappers of Gradle 6.9, 7.6, 8.10 and main, Maven Wrapper 3.3 and Laravel Sail, judged as text, none run: in a build of 1 November, in v0.18.2 and on 23 December. What the guard allows today (judged, not run): `gradle test` or `mvn test` where installed, `java -classpath gradle/wrapper/gradle-wrapper.jar org.gradle.wrapper.GradleWrapperMain test`, and `docker compose exec laravel.test php artisan test`.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: the releases since at least v0.18.2 refuse the same lines, so this cut makes nothing worse, and a refusal stops a command and lets none through. The guard allows `gradle test` and `mvn test`, which need the tool installed, and Gradle's own wrapper jar started with `java`. The repair makes the guard less strict about what it only guesses inside a script, which touches decision 5 of adr-2610091150447054. It is made with a decision, every table of refused lines and a review of its own, as the first work after the cut.
