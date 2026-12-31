---
schema_version: 1
id: "iss-2612311745000168"
slug: "a-connect-test-hangs-when-the-shell-sets"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_longhost_test.go"
remedy: "Set TERM=xterm and empty ABCD_ACCESSIBLE and ACCESSIBLE in the test, and have the deadline send input that also ends a line read. Test: the test passes with TERM=dumb in the shell, and a step that never ends fails at the deadline in both drawings."
---

TestConnectDrawsTheWholeHostTheSavedKeyGoesTo hangs when the shell that runs the tests sets TERM=dumb. The test leaves TERM as it finds it, so the question is drawn as a numbered list that reads whole lines; its Escape presses end nothing, and the Ctrl-C it sends at its deadline does not end that read either, so the run waits for the package's time limit. The repair of iss-2612162141124394 covers only the drawn question. A person at a dumb terminal is not stuck: the numbered list offers Back.
