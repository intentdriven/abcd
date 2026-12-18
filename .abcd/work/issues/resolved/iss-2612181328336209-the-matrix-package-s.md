---
schema_version: 1
id: "iss-2612181328336209"
slug: "the-matrix-package-s"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "preflight of ptyready-1218"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/run_test.go"
remedy: "take every folder holding an opencode program off PATH in the matrix package's TestMain, as the experiment package's does; tests that need a fake opencode set PATH themselves"
resolution: "the matrix TestMain now drops every PATH folder holding opencode; the test fails before and passes after with opencode installed, and the whole package passes"
impact: internal
---

The matrix package's TestAResumeWhoseKeyWentRefusesBeforeItWritesAnything failed in a local preflight on an account with opencode installed: a cell's start asks the opencode it finds on PATH which address its settings give the provider, and the operator's own install answered for a home the tests do not hold. Its TestMain repointed HOME but left PATH alone; 35f6c1a511 closed the same leak for the experiment package only. CI has no opencode, so it passes there.
