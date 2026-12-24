---
schema_version: 1
id: "iss-2612091915563299"
slug: "the-bundled-rules-have-almost-no-room"
severity: "minor"
category: "tech-debt"
source: "agent-observation"
found_during: "session notes of 9 Dec, adding the ANSWERING command rule on cmdrule-1209"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/steering_test.go"
remedy: "Before the next bundled rule lands, either raise the budget with its grounds written beside the constant (what the host's output cap allows and what the memory floor needs), or shorten the longest domains until a working margin returns."
related_intents: [itd-2612241024469494]
---

The bundled rules have almost no room left under their together-budget. TestEveryBundledDomainTogetherFits sends every bundled domain at once and requires the result to fit the rules budget of 7000 bytes; with the ANSWERING command rule that the cmdrule-1209 branch adds, 16 bytes remain on that branch, so the next edit to any bundled rule fails the test and leaves whoever makes it choosing, under pressure, between cutting another domain's wording and moving the budget.

## Grounds

- pursued: shortening the first rules is expected to leave at least 700 bytes free with every duty, ban and exception kept; a bundled rule edit that again fails the together-budget test soon after would show it wrong
