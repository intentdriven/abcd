---
schema_version: 1
id: "iss-2612160833346777"
slug: "fence-shuts-the-ports-tests-open"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Settle before step 10 whether a launch that tests gets allowLocalBinding, and say in the spec's network list and in the guide that such a launch can then reach every server on this computer; add a fence-tagged test that opens a port."
---

Under the fence's planned network policy a test that opens a port on this computer is refused, so a fenced lane or a drive's fenced preflight cannot run abcd's own tests on macOS: of three packages tried with srt 0.0.83, two ended in a panic at the first such test and 310 of 436 tests never ran, and with srt's allowLocalBinding on the ports opened. That setting opens every local port, servers the person runs included. Nothing is built yet.
