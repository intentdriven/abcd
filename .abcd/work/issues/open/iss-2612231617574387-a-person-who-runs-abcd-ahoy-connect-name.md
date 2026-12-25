---
schema_version: 1
id: "iss-2612231617574387"
slug: "a-person-who-runs-abcd-ahoy-connect-name"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "Make both early returns exit 2 when any flag that describes the block is given (`--api`, `--base-url`, `--project`, `--location`, `--model`, `--home`, `--key`, `--env`, `--file`, `--field`, `--stream-usage`), naming the flag and the file to edit. Use one shared list for this and for `limitOnlyRerun`, which lacks `--env`, `--file` and `--field`. Test first: the four lines expect exit 2, the flag named, no call and the settings file unchanged byte for byte. `--use` alone and `--weekly-limit` alone still work."
---

A person who runs `abcd ahoy connect <name>` on a configured provider with `--use` or `--weekly-limit`, and names a new model, address or key home on the same line, is told of success while the new value is dropped. Later steps go on to the old model at the old address, and are paid there where the service charges. `runSetup` returns through `setUsesOnly` or `setLimitOnly` before the other flags are read, and `SetUses` points the routes at the block's first model. Run once in a test with four such lines: all exited 0 with nothing on standard error, made no call and saved no new model or address. The same line without `--use` is refused as already configured. `--use` has done this since v0.19.0; `--weekly-limit` is in no release yet. `--use` or `--weekly-limit` alone works as documented.
