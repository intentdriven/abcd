---
id: dcn-2611281556487425
slug: the-checklist-s-credential-field-stays
date: 2026-11-28
---
2026-11-28 — The checklist's credential field stays schema-only until a verb writes it; no credential flag is added to checklist add or set (iss-2611040554222004, which allowed either remedy). Grounds: the open remainder spec spc-2611251849050328 gives the field its writers, an item kind for a credential missing or expiring (step 1) and the blocker sweep that collects credential blockers before the person leaves (step 7), so a flag shaped now would fix the verb's form ahead of that design; and nothing reads the field yet but the list and its render, so no session is blocked without it. The owner refs, which the stop check asks for every turn, get --owner-ref and --clear-owner-refs now. The chapter (.abcd/development/brief/04-surfaces/40-checklist.md) and commands/checklist.md say the field is schema-only. To reverse: add --credential-kind, a repeatable --credential-scope and --credential-expiry to add and set (set replacing the credential whole, with a --clear-credential), validated by the existing credential rule through the same checked write, and drop the schema-only sentences.
