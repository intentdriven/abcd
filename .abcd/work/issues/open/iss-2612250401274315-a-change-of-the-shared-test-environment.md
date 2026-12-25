---
schema_version: 1
id: "iss-2612250401274315"
slug: "a-change-of-the-shared-test-environment"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
remedy: "Before such a change is reviewed, list the packages whose code or tests read a variable the change sets and run them. A test changes a variable in a fixture repository and reads the two packages that use it in the list, and not a third."
---

A change of the shared test environment is reviewed without running the packages that read it, so a package nobody named breaks. On 24 December 2026 a test change that sets XDG_CACHE_HOME for every run broke a test of another package, found only when that package was run whole. Any project whose tests share an environment has the same.
