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
remedy: "Run the cell start's settings query against a real opencode in a write-denying sandbox, with the seal abcd writes, and record what it reports; if it omits the provider block, read the address from where that opencode version reports it, or say in the refusal which opencode versions the check supports."
---

Under the experiment fixture's home, a real opencode asked opencode debug config --pure for the sealed settings reported no address for provider openrouter, so the key-address check refused the cell. Whether a real opencode reports the sealed provider block in an operator's own home is not known: if it does not, no opencode cell would start on any machine, and the change that added the check recorded that no live run was made.
