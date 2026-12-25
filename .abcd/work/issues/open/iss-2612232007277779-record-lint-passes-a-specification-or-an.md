---
schema_version: 1
id: "iss-2612232007277779"
slug: "record-lint-passes-a-specification-or-an"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/speclinks.go"
remedy: "Put both limits in `internal/core/recordid`, which spec, intent and lint already import (lint cannot import intent). Have record-lint report a blocker above them, in `validateSpecWellFormed` and `validateIntent`, naming the size, the limit and what to do: move evidence sections to a research note. No early warning. The store must not skip the file: `spec close` could then ship an intent early. Test, failing first: a well-formed record of 262,145 bytes is a blocker in the lint, as it is refused by the store; at 262,144 both accept it. Separately, `staleusage.go` caps command pages at the same number: raise it to 1 MiB."
---

record-lint passes a specification or an intent that abcd's own store refuses to read because of its size: the lint reads up to 8 MiB, the store 262,144 bytes. The lint is meant to refuse every record the store refuses (`internal/core/lint/loaderparity_test.go`). Such a file stops `abcd intent`, `intent ready`, `abcd spec` and `spec close` for every record in the checkout that holds it. In this repository the change is still refused before it lands, because the site-render gate builds the status page, which reads both stores, but only while that page is switched on. The largest specification, spc-2610161751056096, was 195,176 bytes on 23 December 2026, and the largest intent 116,747. Read in the code; the commands were seen to stop in a test repository. In v0.2.0 and later.
