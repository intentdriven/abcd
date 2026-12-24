---
schema_version: 1
id: "iss-2612230851251369"
slug: "after-abcd-embargo-publish-abcd-suggests"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/next.go"
remedy: "Replace that step in next.go with abcd embargo, to list what is still under embargo, offer close after triage for the three closing verdicts, and update the copy of the step in commands/embargo.md. Test: no next step of publish names a call that Close refuses."
---

After abcd embargo publish, abcd suggests closing the advisory once it is published, and that command is always refused. publish records the publication time, and Close in close.go refuses any advisory that has one. It also refuses a verdict that does not end the private track, which a published vulnerability does not, so the step is refused just the same after a bare publication plan. An agent following the next steps gets a refusal and a wrong idea of the flow; nothing is sent. This was found by reading; no embargo command was run. It happens every time the suggestion is followed.
