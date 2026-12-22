---
schema_version: 1
id: "iss-2612222316323636"
slug: "testanagentsstartisrefusedunderanyprogra"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "preflight of gemfix-1220"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_test.go"
remedy: "Write the key directly in the loop and, when the closed terminal refuses it, wait for the program to end instead of failing; fail only if it does not end within the test's wait."
resolution: "The ESC loop writes to the terminal itself and treats a refused write as the program ending, waiting for it within the test's wait."
impact: internal
---

TestAnAgentsStartIsRefusedUnderAnyProgramName fails a preflight at random: its loop types ESC until the program ends, and when the program ends and closes its terminal between the 200 ms timer and the write, the write fails with an input/output error and ptytest's Type ends the test. Seen in a full preflight on 22 Dec in the go run case; the test passes on rerun.
