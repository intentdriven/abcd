---
schema_version: 1
id: "iss-2612162141124394"
slug: "testconnectdrawsthewholehostthesavedkeyg"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_longhost_test.go"
remedy: "Press ESC again every 100 ms from the draw until the step ends; at the deadline close the master end so the read ends and the test fails naming the step with the screen's text."
resolution: "internal/surface/cli/ahoy_connect_longhost_test.go: escapesOnceDrawn presses ESC repeatedly and ends the read at its deadline; TestEscapesOnceDrawnEndsAQuestionThatNeverEnds"
impact: internal
---

TestConnectDrawsTheWholeHostTheSavedKeyGoesTo hung until the 70-minute limit on a Linux runner: it pressed ESC once and gave up silently after 20 seconds, so a press the answer loop dropped (a key typed between the draw and the loop's second clearing of typed-ahead keys, which is by design) left the question blocked in a read for ever.
