---
schema_version: 1
id: "iss-2612241843509039"
slug: "before-somebody-lets-abcd-work-alone-in"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, ninth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Add a read-only table over the last 30 merged pull requests, giving for each check how often it ran, how long after the push it began, how long it took and whether it ever stayed unfinished; the preview of a drain names the command, and it changes nothing about how abcd waits or lands. A test, failing first, gives the command a recorded list of pull requests holding one check that starts late and one that never finishes, and reads both in the table."
---

Before somebody lets abcd work alone in a repository, nothing shows how that repository's checks behave. Some begin seconds after a push, others much later, and some never finish. Whoever plans a night's work has to find that out from old pull requests by hand; here it took three scripts.
