---
schema_version: 1
id: "iss-2612232307486937"
slug: "nothing-compares-the-configuration-that"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch"
remedy: "Add a release check that names each configuration member the last release refuses, so that the release notes tell people to update before the file is changed."
---

Nothing compares the configuration that a change writes with what the last release reads. On 23 December 2026 a new member of a provider block, which makes every older abcd refuse all providers, was found only by a plan reviewer who read old tags. That fault has a record of its own; this one is about the missing check. Any project whose released program reads a configuration that a newer one writes has the same.
