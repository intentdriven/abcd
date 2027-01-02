---
schema_version: 1
id: "iss-2701020403133276"
slug: "owed-start-lost-with-missing-tag"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/owed.go"
remedy: "Take the starting point from the version numbers of the retrospectives in the store and read every local tag not older than the oldest; test first with the tag of the oldest retrospective absent."
---

A checkout that lacks the tag of the oldest retrospective in the store, as after a clone that fetched only some tags, stops naming releases that owe a retrospective although their own tags are there. reflect.Owed looks for its starting point only among the local tags (internal/core/reflect/owed.go), so the start moves to a later retrospective, or to the newest release alone. The person loses the reminder for the releases in between, in that checkout only. Read in the code, not run.
