---
schema_version: 1
id: "iss-2612170927133953"
slug: "an-opencode-builder-with-no-key-abcd"
severity: "major"
category: "security"
source: "plan-review"
found_during: "plan review of itd-2612160144594427"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/cellkey.go"
remedy: "Refuse a keyless launch on a keyed runner: an opencode route with no key abcd holds is shown grey with a short reason and never started, and a subscription is offered only through the claude runner's separate login under the drive's walls (itd-2612160144594427); a live run first settles whether opencode used its own sign-in, and the record says so either way."
resolution: "An opencode cell is started only with a key abcd hands it: cellKey refuses the three keyless paths with how to store a key, and a local model server block still starts with none. No live run was made: every keyless path is now refused, so whether opencode used its own sign-in no longer decides anything."
impact: fix
---

An opencode builder with no key abcd holds is still launched, on purpose, in case opencode carries a sign-in of its own in the person's home (internal/core/runner/cellkey.go). The checks that refuse opencode's self-signing providers run only when a key was found, so this keyless launch passes none of them. An experiment or build builder can therefore run on whatever opencode is signed in to, outside every wall the drive keeps, and abcd cannot tell whether that login is a subscription; if it is the person's Anthropic subscription reached through a third-party tool, the vendor's terms forbid it (the grounds of dcn-2610020000000016). Found by the second plan review of itd-2612160144594427 on 17 Dec; that opencode does send a keyless call through its own sign-in when abcd writes its provider file is not yet proved by a live run.
