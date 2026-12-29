---
schema_version: 1
id: "iss-2612241623018739"
slug: "abcd-ahoy-remote-says-release-tags-are"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "security review of the ruleset ref-pattern matcher, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Read bypass_actors with the conditions and rules. Where a ruleset the protection rests on has any, say so in the finding's note with the kind and number of the actors, and never print a bare protected. GitHub leaves the list out for a reader without write access to the ruleset, so say then that the bypass list could not be read. Table test with no actor, one that always bypasses, and an answer without the list; check the branch findings for the same gap in the same change."
---

abcd ahoy remote says release tags are protected without looking at who may bypass the rule. ghReleaseTags in internal/core/ahoy/remote_baseline.go reads a tag ruleset's refs and rules and never its bypass_actors list. A ruleset on refs/tags/v* with all three rules and a role that may always bypass it is reported as protected, though anyone with that role can still move or delete a release tag. The release tags ruleset abcd itself creates has no bypass actor, so this concerns rulesets made by hand or inherited from an organization. Found by reading on 24 December 2026; whether the audit's branch findings have the same gap was not checked.
