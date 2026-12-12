---
id: dcn-2612112141255410
slug: in-ahoy-connect-esc-at-the-key-step
date: 2026-12-11
door: two-way
risk: low
reverse: "Revert the round-3 commits on connect-1211."
on_auto: true
---
2026-12-11 — In ahoy connect, ESC at the key step leaves it unanswered (dropKey), so going forward asks it again rather than sending no key; ESC at a key asked again after a refusal goes back past the key at once; a changed name, address, project or location clears the key step and the replace consent whatever the key's source. Once a verification stored the key, a later cancel or interrupt says the block was taken back and the key stays stored under its name, naming abcd ahoy credential, and going back from the uses removes only the routes that run's uses step reported. Grounds: the ruthless review of 4d5de1c, FIX 1 and FIX 2, and the security review's LOW 3.
