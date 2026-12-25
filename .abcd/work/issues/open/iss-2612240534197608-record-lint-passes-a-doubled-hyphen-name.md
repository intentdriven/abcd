---
schema_version: 1
id: "iss-2612240534197608"
slug: "record-lint-passes-a-doubled-hyphen-name"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "work on the issue-resolution check, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/recordid/recordid.go"
remedy: "Give the pattern behind FilenameNumRe the same slug shape as recordFilenameRe, kept in one place. Test, seen to fail first: record-lint refuses iss-5--foo.md and iss-5-foo-.md in each of the three stores, and every committed record still passes."
---

A record file renamed by hand to a name with a doubled or a trailing hyphen, such as iss-5--foo.md or iss-5-foo-.md, passes record-lint, although abcd splits no such name: SplitRecordFilename in internal/core/recordid/valid.go wants single hyphens between words, while the pattern of FilenameNumRe in internal/core/recordid/recordid.go admits any run of small letters, digits and hyphens. The comparison of the file name with the slug in the record is then skipped without a word. This is read from the two patterns, not run. On 24 December 2026 no issue, intent or spec in this repository has such a name, and abcd writes none.
