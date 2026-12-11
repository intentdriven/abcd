---
id: dcn-2612112009490178
slug: a-saved-keychain-key-is-replaced-only-on
date: 2026-12-11
door: two-way
risk: low
reverse: "Remove Choice.Replace, ConnectRequest.ReplaceKey and the connectConfirm prompt; a different value for a saved name is then refused at the store as before."
on_auto: true
---
2026-12-11 — A saved keychain key is replaced only on the person's yes at their own terminal: credential.Choice.Replace, honoured for the keychain home alone, writes the verified value over the item (security add-generic-password -U). ahoy connect asks 'Replace the key saved as <name>? (y/N)' after the service refuses the saved key, and also when a new paste would differ from the saved one, before anything is sent; a no ends the run with exit 2 naming abcd ahoy credential <name>. Off a terminal nothing is ever replaced. Grounds: fix round ruling 7; the second prompt closes the same hole from the other side, since without it a new paste under a saved name would be refused only after a verified call.
