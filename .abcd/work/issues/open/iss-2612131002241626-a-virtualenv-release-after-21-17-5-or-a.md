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

Added 23 December 2026: virtualenv 21.18.0 to 21.19.0 and uv 0.13.16 to 0.14.0, released 14 to 18 December, carry the bash activate templates already kept, byte for byte. Read and judged as text, none run. The ranges in `sourced_stock.go`, `commands/guard.md` and the brief can be raised to 21.19.0 and 0.14.0 with no new file. The record stays open and minor.
