---
schema_version: 1
id: "iss-2612160118263748"
slug: "the-lab-matrix-plan-counts-every"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "planning itd-2612141509467149, 16 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/plan.go"
remedy: "Count the builders' copies alone in the pilot and maximum totals, show the reviewers' readings on a line of their own, and correct the plan test that expects reviewer cells to add copies"
---

The lab matrix plan counts every reviewer cell's tasks as copies, so its pilot and maximum totals are higher than the copies a launch makes: a reviewer reads the builders' copies and is handed none of its own (copiesOf in internal/core/matrix/plan.go counts builder and reviewer cells alike; Launcher.Start hands off builder copies only). A person consents to a count that is too large.
