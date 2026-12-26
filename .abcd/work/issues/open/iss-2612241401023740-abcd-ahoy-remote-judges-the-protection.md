---
schema_version: 1
id: "iss-2612241401023740"
slug: "abcd-ahoy-remote-judges-the-protection"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "building a matcher for ruleset ref patterns, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Ask about several release tags in place of one: a first, a two-digit and a next major version, and the repository's newest release tag where there is one. Report the protection as in place only when every one is covered, and name the first that is not. Table test with refs/tags/v*, refs/tags/v1* and an exclude of refs/tags/v2*."
---

abcd ahoy remote judges the protection of every release tag by one of them. releaseTagProbe in internal/core/ahoy/remote_baseline.go is refs/tags/v1.0.0, and a tag ruleset counts when it covers that ref. So a ruleset on refs/tags/v1*, or one on refs/tags/v* that excludes refs/tags/v2*, is reported as protecting the release tags, though the tag of a 2.0.0 release can still be moved or deleted. Read in the code on 24 December 2026.
