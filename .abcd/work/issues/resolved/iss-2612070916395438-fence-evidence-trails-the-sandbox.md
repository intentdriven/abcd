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
remedy: "Before step 7 of spc-2610161751056096 builds the srt adapter, read every report open against the sandbox runtime at that time, those listed here among them, against the fence's policy, and close this issue with the change that records it. Commit nothing of its result beyond the fact and date of the reading, and take any finding that bears on abcd to a private advisory."
resolution: "The reports open against the sandbox runtime were read against the fence's policy on 29 December 2026."
impact: internal
---

The fence spec's evidence for the sandbox runtime trails it by four releases and does not read five reports open upstream since 20 October 2026 of denies being passed (keychain items, a symlink write deny, a deny pattern with a folder rename, a denied program run by path, a Linux mandatory deny) against the fence's own policy.

Under abcd-fixes-what-it-adds the reports exist without abcd, in a program it does not ship; one becomes abcd's only where the fence's stated policy rests on a deny that fails, and then it is a private advisory until fixed.

## 2026-12-26: the reading is step 7's

This record set step 1 of the spec as the deadline. Step 1 has landed without the reading, and no later step held it. The technical facilitator, on auto, moved it to step 7, since the fence's policy is written there. Whoever builds that step reads the reports ahead of the srt adapter, taking in any opened since this record listed its five.
