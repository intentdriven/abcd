---
id: prn-roles-name-a-need-not-a-vendor
claim_type: criterion
reference: "abcd's agent roles"
comparison: "A role that states the model strength it needs, resolved by the person's own settings, compared with a role that names a vendor, a model or a vendor's reasoning-level name in its own definition."
evidence: [dcn-2612161229048863, itd-2612161234177016, itd-2611101419006280]
---

# Roles name a need, never a vendor

**The rule.** An agent role states what it needs from a model, as a strength
named for its use, and never names a vendor, a model or a vendor's own word
for how hard the model thinks. Which vendor, model and depth meet that need is
decided by the person's own settings, at the moment the role runs, and the
role's result says what actually ran.

**Why.** A vendor or a model written into a role ages faster than the role.
Models are replaced every few months, each vendor names its reasoning levels
differently and offers a different subset on each model, and a role that
names one of them is wrong on every host and every machine that lacks it.
The evidence for preferring one vendor as a reviewer is weak and runs both
ways: a reviewer from another vendor was not reliably better than the same
model in a fresh session, and one cross-vendor direction made review worse,
while the reviewer's strength mattered more than its maker. What a role can
say truthfully is what it needs.

It also keeps money and data with the person. A vendor choice decides who is
paid and which company receives the code under review, and those are the
person's decisions, not a role author's or a repository's. A role that names
its need leaves both where they belong.

Independence between reviewers, where it matters, is a property of a pairing
the person may ask for, not a vendor written on each role.

The idea, its research and both reviews are recorded in the private ideate
verdict on modular agent roles of 16 December 2026; the person confirmed this
principle as part of that idea's split the same day.
