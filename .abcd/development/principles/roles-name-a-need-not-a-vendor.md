---
id: prn-roles-name-a-need-not-a-vendor
claim_type: criterion
reference: "abcd's agent roles"
comparison: "A role that states the model class it needs, resolved by the person's own settings, compared with a role that names a vendor, a model or a vendor's effort word in its own definition."
evidence: [dcn-2612161240062877, adr-2612100728170293, itd-2611101419006280, dcn-2612161515497836]
---

# Roles name a need, never a vendor

**The rule.** An agent role states what it needs from a model, as one of
abcd's model classes, and never names a vendor, a model or a vendor's own
word for how hard the model thinks. Which vendor, model and effort meet that
need is decided by the person's own settings, at the moment the role runs,
and the role's result says what actually ran.

**Why.** A vendor or a model written into a role ages faster than the role.
Models are replaced every few months, each vendor names its effort levels
differently and offers a different subset on each model, and a role that
names one of them is wrong on every host and every machine that lacks it.
The classes are already how abcd names a model's strength
(itd-2611101419006280), so a role that states a class says something every
host can resolve.

The public evidence for choosing a reviewer by vendor is weak and runs both
ways. In a study of 900 review sessions on planted errors, a strong reviewer
from another developer was not significantly better than the same model
reviewing in a fresh session, though the two found partly different errors
(Song, 2026, <https://arxiv.org/abs/2610.01471>). In a study of 116 coding
tasks, one cross-vendor review direction raised the pass rate and the other
lowered it (Xiang and others, 2026, <https://arxiv.org/abs/2607.21656>).
Neither study separates a reviewer's maker from its strength. What the
evidence does support is narrower: a model rates its own output higher than
people do (Panickssery, Bowman and Feng, 2024,
<https://arxiv.org/abs/2404.13076>), which is a reason to keep the writer's
own model from reviewing its work, a rule about a pairing, not about a vendor
written on each role.

It also keeps money and data with the person. A vendor choice decides who is
paid and which company receives the code under review, and those are the
person's decisions, not a role author's or a repository's
(adr-2612100728170293). A role that names its need leaves both where they
belong.

**Bounds.**

- Independence between reviewers, where it matters, is a property of a
  pairing the person may ask for, not a vendor written on each role. No
  record owns such a pairing yet.
- The table of each class against each vendor's effort words is plumbing for
  the brief's configuration chapter, written when the mapping is built.
  Which model meets each class is settled as the person's own setting, with
  abcd's classes as suggestions (dcn-2612161515497836).

- A host's built-in agent (its reviewer, explorer or planner) is one
  supplier the person's settings may resolve a role to, never a supplier
  written into the role. A verdict-bearing role takes a host agent only as a
  source of findings, unless the person names it the whole supplier on a
  host where it has passed the role's conformance set
  (adr-2612181424594452).

**Promotion.** The rule is unenforced. The check that refuses a role
definition naming a vendor, a model or a vendor's effort word, which
itd-2612161234177016 proposes, would promote it to a discipline.

**Where it was ruled.** The person confirmed this principle on 16 December
2026, as part of the split of the agent roles idea (dcn-2612161240062877).
