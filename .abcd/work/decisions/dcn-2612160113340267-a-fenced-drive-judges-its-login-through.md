---
id: dcn-2612160113340267
slug: a-fenced-drive-judges-its-login-through
date: 2026-12-16
door: two-way
risk: low
reverse: "Take CheckLogin back out of the fence in the spec's summary and in steps 7 and 14, and name another judge of a missing login there."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — A fenced drive judges its login through the fence (spc-2610161751056096 steps 7 and 14, technical facilitator): where the fence is up, CheckLogin asks the harness for its login status inside Fence.Wrap, on the profile's own policy, after the fence's check has passed. Grounds: the keychain is denied to every launch, so the same question asked from outside would find a login on a Mac that no fenced agent can use, and the drive would start on agents that cannot sign in. The harness answers from its own file, so abcd still reads no login. An unfenced drive and abcd start, which opens the person's own session, ask as they do today. Whether the status tells an expired login from a current one is measured in step 1; where it does not, the wall proof, the drive's first live launch, is what refuses an expired one.
