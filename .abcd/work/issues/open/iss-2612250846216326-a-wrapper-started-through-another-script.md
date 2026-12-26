---
schema_version: 1
id: "iss-2612250846216326"
slug: "a-wrapper-started-through-another-script"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reading of the guard repairs of 24 and 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "There are two ways. One is to have the guard read the string of a wrapper that one more script or string starts; test that the two forms above are refused today and allowed after, and that the same forms with `git push --force` inside stay refused. The other is to go on refusing and have the refusal of both forms say to start the wrapper on the command line itself; test that it says so. Either way a string that spells a dangerous command stays refused."
---

A wrapper started through another script is still refused. The guard (`abcd guard hook`) refuses a project's own wrapper when a script or a `bash -c` string starts it and the wrapper itself hands the shell a string (Gradle's `eval`, a Maven wrapper's `trap` action): `bash -c './gradlew test'`, and `bash build.sh` where build.sh holds `./gradlew test`, are refused as `execute-string-uninspectable`, while `./gradlew test` on the line runs. These are everyday build lines and harmless. Seen with the Gradle wrapper of 8.10 and of its main branch, and with the Maven wrapper of spring-petclinic (`bash -c './mvnw test'`); the jar-starting Maven Wrapper 3.3 script runs in both forms. Judged as text on 25 December 2026 with a source build holding the default branch as it stood that morning; nothing was run. The same refusal for abcd's own launcher script is iss-2610311714054375, so one repair should read both.
