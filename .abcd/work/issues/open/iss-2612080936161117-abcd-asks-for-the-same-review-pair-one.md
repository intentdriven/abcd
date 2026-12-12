---
schema_version: 1
id: "iss-2612080936161117"
slug: "abcd-asks-for-the-same-review-pair-one"
severity: "minor"
category: "future-work-seed"
source: "user-observation"
found_during: "away interview, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing"
remedy: "A per-repository review policy in .abcd/config.json that maps a change class (named by paths and by the record's severity or category, for example payments, security-surface, docs) to the reviewers it needs, as counts of humans and agents with their roles; land reads the policy, names the class a change falls in and refuses to arm until each required review is on record, a human review being an approving forge review by someone other than the author; the default policy is today's agent pair, so nothing changes until a repository declares one; prior art to check first: GitHub rulesets with required reviewers per path (CODEOWNERS) and two-person rules in change-management practice"
---

abcd asks for the same review pair (one security reviewer and one demanding code reviewer, both agents) whatever a change touches. A repository abcd manages cannot say that some changes need more: for example, that a change touching payments needs two human reviewers, or that a change on a security surface needs one human and one agent reviewer. The person raised this on 8 Dec as a capability every managed repository should be able to configure.
