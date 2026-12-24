---
id: dcn-2612232037352931
slug: two-refusals-of-the-shell-guard-are
date: 2026-12-23
door: two-way
risk: low
reverse: "Build both repairs before the cut."
on_auto: true
---
2026-12-23 — Two refusals of the shell guard are carried past the cut after v0.19.1: a project's own build wrapper, such as `./gradlew test` (iss-2612232037339598), and the line that starts nvm, conda, sdkman, rvm or ESP-IDF (iss-2612232037319399). Both are graded major, because they stop everyday work with common tools and the printed advice cannot be followed. Both stand in the releases since at least v0.18.2, so this cut makes neither worse, and a refusal stops a command and lets none through. The repair makes the guard less strict about what it only guesses inside a script, which narrows decision 5 of adr-2610091150447054. Such a change needs a decision, every table of refused lines and a review of its own, not the last hours before a cut. It is the first work after the cut.
