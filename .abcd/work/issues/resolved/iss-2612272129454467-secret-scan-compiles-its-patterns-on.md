---
schema_version: 1
id: "iss-2612272129454467"
slug: "secret-scan-compiles-its-patterns-on"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a slow race-detector run of the checklist package"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/scanner/scanner.go"
remedy: "Compile each derived expression once, keyed on the expression, in a bounded store; build the bundled set once."
resolution: "Derived expressions are compiled once per expression and kept in a bounded store; the bundled pattern set is built once. A test counts the compiles."
impact: internal
---

Every secret scan compiled its derived search patterns again: the anchored probes, the joined junction generators and the glued-token forms, and the bundled set itself on each request for it. In a CPU profile of the checklist package tests, building was nearly all of the time spent in the scan call.
