---
schema_version: 1
id: "iss-2612261037422343"
slug: "a-join-of-two-reviewed-branches-can"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "choosing which reviewed code branch a reviewed records branch would land with, 23 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "Give abcd a check to run ahead of a join: read both branches' commit trailers for who wrote them, set that against the models available to each review role, and say plainly when no permitted reviewer remains or when some writer cannot be told."
---

A join of two reviewed branches can leave nobody eligible to review it, and abcd gives no warning beforehand. In a repository that bars a model from reviewing its own work, each branch may have had a permitted reviewer while the commit that holds both has none, because between them the two were written by every model the review roles can use. The join gets made and only then is the dead end found. This came up on 23 December 2026, when a records branch had to be moved to a different travelling partner.
