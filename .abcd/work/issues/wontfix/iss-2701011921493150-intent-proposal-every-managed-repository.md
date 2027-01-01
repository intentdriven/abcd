---
schema_version: 1
id: "iss-2701011921493150"
slug: "intent-proposal-every-managed-repository"
severity: "major"
category: "future-work-seed"
source: "managed-repo"
found_during: "abcd inbox report rpt-2612302028158067 from a managed repository (root commit 904b93086a63bee0c0a18ddf64e82742491ad1b310476d6f70b2c3fa3b29604c)"
origin: researcher-authored
production_mode: hand-written
found_at: "abcd ahoy install, abcd lint, abcd launch, abcd site"
remedy: "Answer it with the draft itd-2701011529397548, taken through planning and its open questions; build nothing from this issue directly."
related_intents: [itd-2701011529397548]
wontfix_reason: "Nothing shipped is at fault here: the report asks for a capability, and that request now lives in the draft itd-2701011529397548, where it is planned, built or turned down. Keeping a second open record for it adds nothing."
duplicates: [itd-2701011529397548]
---

Intent proposal: every managed repository can keep standard landing-page material

The landing pages of four projects were each set up by hand, and each raised the same questions about what goes where, under which name and within which limit. The report asks that abcd set this material up in a managed repository, check it with `abcd lint` and say at a release which parts have gone out of date, so that a website elsewhere can build a page from it. The product thinker has agreed to take the proposal up. itd-2701011529397548 is the answer: a draft, which nobody has ordered to be built.

Evidence: rpt-2612302028158067, the report, kept in the inbox.

## Grounds

- declined: Nothing shipped is at fault here: the report asks for a capability, and that request now lives in the draft itd-2701011529397548, where it is planned, built or turned down. Keeping a second open record for it adds nothing.
