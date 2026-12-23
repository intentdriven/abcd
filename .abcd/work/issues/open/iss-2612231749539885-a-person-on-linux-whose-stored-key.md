---
schema_version: 1
id: "iss-2612231749539885"
slug: "a-person-on-linux-whose-stored-key"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/credential/keychain.go"
remedy: "In `resolveIndexed`, where the index names the keychain and the lookup answers `ErrNotSet`, refuse with other words, not `ErrNotSet`: the keychain gave no key (locked, no desktop session, or item removed). Name both ways out: unlock it at the desktop, or remove this name's entry from `~/.abcd.noindex/credential-homes.json` and store the key again. Without an index entry (`Saved`, a first store), let `runKeychain` report only whether standard error was empty, and take exit 1 as no item only then. Tests, failing first: an indexed key is not `ErrNotSet` with a silent or a noisy fake; an unindexed silent exit 1 still is."
---

A person on Linux whose stored key cannot be read at the moment (a locked keyring, no desktop session) is told by `abcd ahoy connect`, and by calls needing it, that it is not set, and is sent to store it with `abcd ahoy credential <name>`. `Walk` reads the stored key first, so storing it ends in the same words: a circle, with no second paid call. `keychainLookup` takes exit 1 with empty output from `secret-tool` as no item, and `runKeychain` drops standard error, although abcd's own index says the key is in the keychain. Documented in libsecret: a failed lookup prints an error. Inferred from its source: a dismissed unlock prompt is silent. What happens over ssh is unknown. A hand-removed item gives the same circle on macOS. Read in the code; nothing was run on Linux.
