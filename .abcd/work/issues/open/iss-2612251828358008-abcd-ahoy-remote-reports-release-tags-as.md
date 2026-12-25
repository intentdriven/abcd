---
schema_version: 1
id: "iss-2612251828358008"
slug: "abcd-ahoy-remote-reports-release-tags-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Where the details of a ruleset do not parse, report the release tags as unknown and name the ruleset, unless the rulesets that were read already cover all three rules. Table test with a cut body and with a body that is not JSON."
---

abcd ahoy remote reports release tags as plainly unprotected where the details of a tag ruleset could not be read as JSON or were cut short. ghReleaseTags in internal/core/ahoy/remote_baseline.go skips such a ruleset and goes on, and the forge call drops whatever of an answer is past its output bound without an error, so an over-long ruleset arrives cut and no longer parses. The finding says unprotected and nothing says that a ruleset was left out, so a person may add a second ruleset to a repository that already has one. The same audit answers unknown, with the cause, where the call for a ruleset fails. Found by reading on 25 December 2026; no run has shown it.
