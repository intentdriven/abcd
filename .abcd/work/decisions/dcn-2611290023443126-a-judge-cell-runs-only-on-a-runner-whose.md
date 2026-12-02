---
id: dcn-2611290023443126
slug: a-judge-cell-runs-only-on-a-runner-whose
date: 2026-11-29
---
2026-11-29 — A judge cell runs only on a runner whose tool grants abcd can rely on, which today is the claude runner: a reviewer, matcher or proposer cell declared on any other runner (opencode among them) is refused when the matrix declaration is read, naming the cell and its runner, before anything is planned, spent or launched. Builder cells are unchanged and run on any runner. This replaces the transcript check dcn-2611282350044411 placed on judges whose runner leaves permissions to its own configuration, which is removed. Grounds: a judge is handed its request and nothing else, and only a runner that passes and enforces its grants can hold it to its folder; a check made after the judge has run can only find a read, never prevent one. To reverse: give that runner a sealed permission configuration for judge cells, prove with a test that it holds a judge to its folder, and add the runner to confinedRunners in matrix declaration.go.
