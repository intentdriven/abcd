---
schema_version: 1
id: "iss-2612160113336291"
slug: "unparseable-steps-section-reads-ready"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reviewing the sandbox spec's records"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/specstepsserial.go"
remedy: "Add a record-lint rule that fails an open spec whose Steps section spec.ParseSteps refuses, quoting the parser's line, and have abcd intent ready withhold READY on the same refusal while the serial-by-default warning stays advisory; proven by a test over a spec with two needs lines on one step that both refuse where abcd build refuses."
---

A planned intent whose spec has an unparseable Steps section reads READY and lints clean, and only abcd build refuses it. A second needs line under one step is enough: spec.ParseSteps refuses the section, stepsCheck in internal/core/intent/ready.go shows that refusal as an advisory warning under a READY verdict, and checkSpecStepsSerial (internal/core/lint/specstepsserial.go:61) skips a section the parser refuses, so record-lint says nothing at all. The build refuses the same section in startStepsRow (internal/core/intent/startcheck.go). Seen on spc-2610161751056096 at 970c2e161, which passed the record gates with two needs lines on its step 14.
