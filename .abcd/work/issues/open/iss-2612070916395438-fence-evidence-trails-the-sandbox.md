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
remedy: "Before step 1 builds, read each open bypass report against the fence's policy and record for each whether the policy is exposed, sending a confirmed exposure to a private advisory and never to a committed record, and close this issue before step 1 ships."
---

The fence spec's evidence for the sandbox runtime trails it by four releases and does not read five reports open upstream since 20 October 2026 of denies being passed (keychain items, a symlink write deny, a deny pattern with a folder rename, a denied program run by path, a Linux mandatory deny) against the fence's own policy.

Under abcd-fixes-what-it-adds the reports exist without abcd, in a program it does not ship; one becomes abcd's only where the fence's stated policy rests on a deny that fails, and then it is a private advisory until fixed.
