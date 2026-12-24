---
schema_version: 1
id: "iss-2612241550456363"
slug: "no-adr-for-the-no-switching-rule"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "planning the settings screens"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief"
remedy: "Once the person has marked both decisions reviewed, write one ADR that states who may move work between subscriptions and keys and when, and one brief invariant that points at it, in the same change as the amendments of iss-2612241404268898."
related_intents: [itd-2612241549284040]
---

The ruling that abcd never moves work from one subscription to another by itself (dcn-2612241412591208) and the answers that complete it (dcn-2612241549285141) are decisions only. The rule binds every runner and every screen, so it is a trust rule, and a reader of the architecture decisions or of the brief's invariants does not meet it.
