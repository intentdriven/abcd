---
schema_version: 1
id: "iss-2612172205234690"
slug: "under-the-experiment-fixture-s-home-a"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "heldclock-1217 preflight"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/cellkey.go"
remedy: "Run the cell start's settings query against a real opencode in a write-denying sandbox, with the seal abcd writes, and record what it reports; if it omits the provider block, read the address from where that opencode version reports it, or say in the refusal which opencode versions the check supports. Have the refusal say apart a query that failed or timed out from one that answered without the block."
---

Under the experiment fixture's home, with a real opencode on PATH, the key-address check refused the cell for provider openrouter, saying opencode did not say which address its settings give it. That refusal is what was seen; the check gives the same one when the query `opencode debug config --pure` fails or times out, so whether that opencode answered without the provider block, or did not answer, is not known. If a real opencode never reports the sealed block, no opencode cell would start on any machine. The hand run watched on 16 Dec (dcn-2612161057230220) checked where the key went, and does not say whether the settings query printed the block.
