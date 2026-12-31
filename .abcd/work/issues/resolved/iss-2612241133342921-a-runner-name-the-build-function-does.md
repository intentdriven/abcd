---
schema_version: 1
id: "iss-2612241133342921"
slug: "a-runner-name-the-build-function-does"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "scoping of itd-2612241131523235"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/config.go"
remedy: "Give each runner one entry in a table holding its constructor, its own vendor and how its models are admitted, have the build function refuse a name with no entry, and test that every name in the runner list has one. Do it before the first change that adds a harness."
resolution: "Each runner has one table entry, and a name with none builds a runner that starts nothing; a test holds every listed name to an entry."
impact: internal
---

A runner name the build function does not know is started as Claude: the function that builds an enabled runner tests for opencode and takes everything else as Claude. It cannot happen with today's two names, since a third is refused when the configuration is read, but a change that adds a harness to the list and misses this place would start Claude under that harness's name. Model admission is wired the same way, with one exception for Claude's own vendor, so each harness that runs on its own sign-in needs an exception of its own.
