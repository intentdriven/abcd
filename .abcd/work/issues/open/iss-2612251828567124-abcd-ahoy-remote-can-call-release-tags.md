---
schema_version: 1
id: "iss-2612251828567124"
slug: "abcd-ahoy-remote-can-call-release-tags"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reviews of two changes, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Build this with iss-2612241401023740: probe a version with a two-digit number in each part in turn (v1.0.10, v1.10.0, v10.0.0), and table test that a ruleset on three one-digit sets does not count as protection."
---

abcd ahoy remote can call release tags protected where a tag ruleset covers only versions of one digit in each part. This holds once the change that reads character sets in ruleset ref patterns as GitHub does is on main, and it adds a case to iss-2612241401023740, which is not on main yet. The one probe is refs/tags/v1.0.0, so a ruleset on refs/tags/v[0-9].[0-9].[0-9] counts as protecting the release tags, although it does not cover v1.0.10, v1.10.0 or v10.0.0, and the tag of any such release can be moved or deleted. The remedy of that record asks for a two-digit version without saying which part holds the two digits. Found by reading on 25 December 2026; no run has shown it.
