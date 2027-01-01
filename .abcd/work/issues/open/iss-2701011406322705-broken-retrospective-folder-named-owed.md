---
schema_version: 1
id: "iss-2701011406322705"
slug: "broken-retrospective-folder-named-owed"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/owed.go"
remedy: "Return an error naming any release-tag entry that is no real directory or whose README cannot be probed, as the store itself is refused; test first that Owed over a symlinked release folder returns an error naming it."
---

When the folder kept for one release retrospective is a symlink, a plain file or cannot be read, bare abcd counts that release as owing one and says nothing about the folder. writtenRetrospectives passes over an entry that is no directory and drops the error of the presence probe (internal/core/reflect/owed.go:94-101); only the store folder itself is refused when something else occupies it. The person is sent to write a retrospective whose place is already taken, with no word of what stands there.
