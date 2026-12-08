---
schema_version: 1
id: "iss-2612070916380103"
slug: "fence-policy-leaves-the-persons-files"
severity: "minor"
category: "security"
source: "agent-finding"
found_during: "sandbox lab lab-261205163207-db84663, 7 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Narrow the fence's read scope in the spec's step 1 to the builder's worktree, its toolchain and module caches and the folders it re-allows, and probe it on both platforms before the step builds."
---

The fence spec's step 1 settings deny reads only to eight credential paths and leave every other file of the person readable to a fenced agent, while the sandbox runtime it adopts can hold reads to re-allowed folders inside a denied one, which the lab confirmed on this Mac and both rival fences do by default.

Under abcd-fixes-what-it-adds this gap is abcd's own: the read scope is a policy abcd writes for the fence, so abcd closes it before the fence's first step ships.
