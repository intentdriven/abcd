---
schema_version: 1
id: "iss-2612231250182497"
slug: "on-linux-or-wsl-without-secret-tool-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/credential/walk.go"
remedy: "In internal/core/credential, add one check that the chosen place can take a new value, with the tests Set makes: the keychain tool is there, the key file is not in a git working tree, and abcd's folder is not a link. Call it from CheckConnect, before the paste, and from Walk, before Verify; Set keeps its own checks. Leave out or mark the keychain row where the tool is missing. A secret-tool with no keyring service would still fail at the write; at a terminal, then ask again where the key should live, keeping the other answers. Test, failing first: a new TestWalkRefusesBeforeVerifyWithoutAKeychainTool in internal/core/credential, using withNoKeychain, asserts that Verify is never called."
---

On Linux or WSL without secret-tool, `abcd ahoy connect` offers the keychain first, takes the pasted key, makes the paid test call, and only then says that it cannot keep the key. The run ends and the answers are lost. A plain Debian, a server or WSL often lacks that tool. In internal/core/credential/walk.go, Walk calls Verify before Set, and only Set looks for the tool. abcd's key file has the same order: a home folder inside a git working tree is refused only after the call. A comment in internal/core/oracle/connect.go says that a setup which cannot store its key is never billed; in these two cases that is false. The call is at most 16 tokens, so the loss is mostly time and a second paste. The message does name other places for the key. Read in the code, not run. The keychain-first screen dates from 11 December 2026; the order in Walk is older.

Added 23 December 2026: a name that another home already holds is refused after the paste instead of before it.
