---
schema_version: 1
id: "iss-2612251828360642"
slug: "abcd-ahoy-remote-leaves-out-every-active"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Page through the list, and where active tag rulesets remain unread and those read do not cover all three rules, report unknown and say how many were not read. Table test with twenty-one active tag rulesets where only the last protects."
---

abcd ahoy remote leaves out every active tag ruleset after the twentieth without saying so. ghReleaseTags in internal/core/ahoy/remote_baseline.go stops reading at maxTagRulesets and judges the release tags from the rulesets read, so a repository whose protecting ruleset comes later, for instance one with many inherited from an organization, reads as unprotected. The list of rulesets is also asked for once, without paging, so a ruleset past the first page of the forge is never seen. Found by reading on 25 December 2026; no run has shown it.
