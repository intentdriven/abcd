---
schema_version: 1
id: "iss-2612231534289718"
slug: "a-gated-run-started-with-nohup-leaves"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Have implement load start its command with the hang-up signal at its default, in a session of its own when the gate itself had the signal ignored, so that a run kept alive with nohup still outlives its terminal; a test starts the gate with hang-up ignored and finds it at its default in the command."
---

A gated run started with nohup leaves the hang-up signal ignored in every program under it, so a test that waits for a program to end when its terminal closes fails or hangs. On 23 December 2026, in a whole run of internal/surface/cli started that way, one such test failed and another hung until the 40-minute limit: 40 minutes of one slot (measured from the run's log). That nohup is the cause is inferred; the two tests had not been run again without it. In the code, implement load passes interrupt and terminate on to its command and does nothing about hang-up. Any project with a test that closes a terminal has the same.
