---
id: dcn-2612112141235263
slug: the-terminal-check-on-ahoy-connect-use
date: 2026-12-11
door: two-way
risk: low
reverse: "Restate the stronger claim only once a check that a pseudo-terminal cannot pass exists."
on_auto: true
---
2026-12-11 — The terminal check on ahoy connect --use, and the person-only steps behind it (picking a saved key, the yes to replace one), are a mistake filter in adr-42's sense, not a security boundary: an agent that wraps the command in a pseudo-terminal passes it, and one that can run the platform's keychain tool or edit ~/.abcd.noindex/config.json needs no abcd verb at all. The code, commands/ahoy.md and the brief say what is delivered, 'refused off a terminal', and claim no more. Grounds: the security review of 4d5de1c, LOW 2; closing the route is not abcd's, since the same shell reaches the store and the file directly.
