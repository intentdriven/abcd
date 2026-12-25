---
schema_version: 1
id: "iss-2612240110346057"
slug: "tests-can-pass-in-every-local-run-on-a"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Run the tests a branch adds or changes once in the other system's shape before a push: the temporary folder below the home, a `.config` folder with a file in the stand-in home, and four cores; it needs no container. A line in every review brief names the systems the tests run on. A test of the step runs a test that holds only on the first system and sees it fail."
---

Tests can pass in every local run on a Mac and fail only at GitHub's Linux machine. On 24 December 2026 fourteen new tests of a release failed there after 56 minutes (reported), although three full local runs had passed (counted). The commit that repairs them gives three causes: on Linux the stand-in home already holds a `.config` folder, which the test git setup makes; the temporary folder lies below the home, so a message shows a path under it with `~`; and the machine has four cores, the same as a load cap that four tests ran with. It cost about two hours of the release (estimate), of which the repair was 28 minutes (measured). iss-2612140939200804 is another difference between a local run and CI, in the git settings. Any project built on one system and checked on another meets this.
