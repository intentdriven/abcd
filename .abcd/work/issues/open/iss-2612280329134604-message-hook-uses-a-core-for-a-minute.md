---
schema_version: 1
id: "iss-2612280329134604"
slug: "message-hook-uses-a-core-for-a-minute"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "measurement of 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Take a processor profile of one drain of a 10 MB transcript in a lab home, then see whether only the new part can be masked and whether two sessions ever drain at once."
---

The message hook of v0.19.2 can use a full core for up to a minute. Measured on 26 December 2026: four sessions at once each ran the prompt router at 94 to 100 percent of a core, still running after 40 to 56 seconds, about four cores of sixteen together while the running tests took about one; the hook's own limit is 120 seconds. Every message to a session starts it, an agent report included, so one message to all sessions starts about ten, and the load stays above the figure below which the load gate admits a test run. The session log is not the cause (only its end is read) and there is no backlog in the staging folder. Suspected, not shown: the live drain masks a long-lived agent's whole transcript of 5 to 10 MB again each time it is staged at one of its stops.
