---
id: dcn-2612112009414684
slug: ahoy-connect-uses-a-key-the-keychain
date: 2026-12-11
door: two-way
risk: low
reverse: "Restore the silent reuse in askKey and savedKey() in the flow, and drop the KeyUsedBy check."
on_auto: true
---
2026-12-11 — ahoy connect uses a key the keychain already saved only on the person's choice at their terminal: the key step becomes a list of 'Use the key saved as <name> (sent to <host>)' and 'Paste a new key', and the list opens on the paste so the saved key is never taken by ENTER alone. A credential another configured provider's block reads is never offered, and off a terminal or with --json the keychain is not read at all; the key comes on stdin. Grounds: the security and ruthless reviews of 7d94fb6 found the saved key sent to whatever host the run named, unseen (fix round ruling 1).
