---
schema_version: 1
id: "iss-2612241445117485"
slug: "no-command-says-which-findings-are-put"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/deferral.go"
remedy: "Give the rows of `abcd capture list` the release a record is put off past and its reason, in the text and the JSON, and have bare `abcd capture` count the open records that are put off, by release. A test puts a record off and reads both."
---

No command says which findings are put off, past which release and why. Bare `abcd capture` counts the open records by severity, and the rows of `abcd capture list --json` carry neither `deferred_after` nor `deferral_reason`, so on 24 December 2026 the numbers were counted by a script before a release and again after it. Any project that cuts releases with abcd has the same.
