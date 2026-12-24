---
schema_version: 1
id: "iss-2612231919586257"
slug: "a-person-who-cancels-abcd-ahoy-connect"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_flow.go"
remedy: "Let `ahoy credential <name>` answer for a name that no provider reads but `credential.Where` finds: exit 0, its home, that nothing reads it, `abcd ahoy connect <name>` to use it, and how to remove it by hand (the keychain service and account, or the file and its entries). Add such names to the bare list. Add no delete: one line could remove a key another tool or repository uses, so that needs its own decision. Test, failing first: after `UndoConnect`, the command the note names exits 0 and names the home. Build with iss-2612112258499363, whose remedy names each stored key with this same command and would otherwise spread the fault."
---

A person who cancels `abcd ahoy connect` after their key was verified and stored is told that `abcd ahoy credential <name>` says where it lives, and that command exits 2. `UndoConnect` has just taken back the provider block, and `CredentialService` knows names from configured providers only; the bare list leaves the name out too. Keeping the key is decided (dcn-2612112010006160, dcn-2612112141255410). `ahoy connect` under the same name, with the keychain chosen at a terminal, finds a key held in the keychain and offers it, but no verb lists or removes it. It takes going back past the verification and then cancelling, with a name no other provider reads, so it is rare. First release: v0.19.0. The refusal was seen with an invented key; the cancel was only read, and no test was run.
