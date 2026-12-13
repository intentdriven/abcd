---
schema_version: 1
id: "iss-2612131002241626"
slug: "a-virtualenv-release-after-21-17-5-or-a"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/stockactivate"
remedy: "Add a check, run on a schedule and when abcd is updated, that fetches the bash activate template of the latest virtualenv and uv releases, compares each against the templates pinned in internal/core/guard/stockactivate, and reports any new template with the release that carries it, so it is pinned with its covers line and licence before users meet the refusal."
---

A virtualenv release after 21.17.5 or a uv release after 0.13.15 that changes its bash activate template writes a script the guard no longer reads as stock, so a line that sources it and then writes is refused again, and no test, check or record notices the drift.
