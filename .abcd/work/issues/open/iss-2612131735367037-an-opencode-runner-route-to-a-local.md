---
schema_version: 1
id: "iss-2612131735367037"
slug: "an-opencode-runner-route-to-a-local"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "local-model setup for the model matrix, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/pin.go"
remedy: "Before a local opencode route launches, and in the matrix plan, ask opencode whether it holds a credential under the provider's name (never reading the key), and refuse naming the person's own command that gives it one (opencode auth login); abcd never logs the harness in (cond-2609221533051474)"
---

An opencode runner route to a local provider whose server needs a key plans clean and then fails at launch: abcd keeps the key in its credential store under the provider block's key name, but the sealed opencode configuration it writes for a local pin names only the base URL and the model, and opencode takes a key from its own store, configuration or environment, none of which abcd's launch fills, so the server answers 401 API key required. Measured 13 Dec on an oMLX server on 127.0.0.1:8000 with opencode 1.18.31: the same run succeeded once opencode's own store held the key under the provider name, and failed with 401 without it. Neither ahoy connect, the matrix plan nor the launch says opencode needs the key.
