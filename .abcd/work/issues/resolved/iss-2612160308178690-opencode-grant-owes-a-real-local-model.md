---
schema_version: 1
id: "iss-2612160308178690"
slug: "opencode-grant-owes-a-real-local-model"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "fixing iss-2612160104546713"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/opencode_session_live_test.go"
remedy: "With the local server up, run from the repository root: ABCD_LIVE_LOCAL_MODEL=local/mlx-community--Ornith-1.0-35B-4bit ABCD_LIVE_LOCAL_BASE=http://127.0.0.1:8000/v1 GOFLAGS=-trimpath go test -tags live -count=1 -v -run TestLiveOpenCodeSession ./internal/core/runner"
resolution: "Run on 2026-12-16 against Ornith-1.0-35B (4-bit) on the local model server, through the installed opencode: the test passed in 25.5 s. The read of the third folder came back as a refused tool call, the session went on, and the receipt was written with the word that stands only in the brief, which lies outside the working directory. The stream showed no separate read of the brief, so how the model was given it is not shown by this run. One run on one model."
impact: internal
---

The opencode grant and the session that outlives a refusal (iss-2612160104546713) have been shown with the installed opencode 1.18.31 on a stub model only. The one run on a real model served on this machine is still owed: the local server was not running on 16 December 2026 when the fix was built, and starting it is the person's call. Until it is made, nothing shows that a local model reads its brief outside its directory, takes the refusal of a third folder as a tool error and goes on to write its receipt.

## Grounds

- pursued: we expect a local model to take a refused path as a tool error and still finish its receipt; a matrix copy that ends at its first refusal would show it wrong
