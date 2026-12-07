---
schema_version: 1
id: "iss-2612070916395438"
slug: "fence-evidence-trails-the-sandbox"
severity: "minor"
category: "security"
source: "agent-finding"
found_during: "sandbox lab lab-261205163207-db84663, 7 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Before step 1 builds, read each open bypass report against the fence's policy and record for each whether the policy is exposed, with a probe where it is."
---

The fence spec's evidence for the sandbox runtime trails it by four releases and does not read five reports open upstream since 20 October 2026 of denies being passed (keychain items, a symlink write deny, a deny pattern with a folder rename, a denied program run by path, a Linux mandatory deny) against the fence's own policy.
