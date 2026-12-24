---
schema_version: 1
id: "iss-2612231740452284"
slug: "nothing-warns-that-a-package-is-close-to"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Warn where a package ends within a tenth of its time limit, naming the package, the time it took and the limit."
---

One package takes 19 minutes alone, and nothing warns before its limit. On 23 December 2026 the whole of internal/core/claim took 1156 seconds in a gated small run, against 25 for the launch package and 353 for the ahoy package, and ended 44 seconds before the 20-minute limit set for it (measured from its log): 19 minutes of a place at the gate. iss-2612231534304548 is about a run that has already reached its limit. Any project whose test runs carry a limit has the same; finding the slow tests of that one package is work for this repository alone.
