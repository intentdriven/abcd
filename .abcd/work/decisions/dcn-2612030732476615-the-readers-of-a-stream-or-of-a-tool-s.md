---
id: dcn-2612030732476615
slug: the-readers-of-a-stream-or-of-a-tool-s
date: 2026-12-03
---
2026-12-03 — The readers of a stream or of a tool's own output take no check for content after their first JSON value: the tag and ruleset reads in internal/core/ahoy/remote_baseline.go and remote_baseline_apply.go, the advisory list in internal/core/embargo/remote.go, the event lines in internal/core/runner/limit_probe.go and the package stream in internal/testreuse/survey.go. Grounds: each reads a stream of values or the answer of a command abcd itself runs (gh api, go list, the harness's event stream), not one document a person or an agent hands in, so it has no single document whose end there is to judge; the readers that take a handed-in document call jsonstrict.NoTrailing after their decode. To reverse: add jsonstrict.NoTrailing(dec) after the decode in the reader, keeping its own refusal, with a test that feeds it its value followed by a stray closer.
