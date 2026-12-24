---
schema_version: 1
id: "iss-2612240353451890"
slug: "two-listings-of-open-pull-requests-read"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/pendingref/pendingref.go"
remedy: "Ask `gh` with `--jq` for only the fields each reader uses, in `listOpen` of `internal/core/pendingref/pendingref.go` and of `internal/core/launch/reland/forge.go`. The answer stays a list, a full page is still noticed, and an empty head repository (a deleted fork) is allowed. Let `reland` say when an answer was cut. Test, seen failing first: a stand-in `gh` that gives 100 entries of 17 KB without a filter and honours `--jq`; both listings return 100."
---

Two listings of open pull requests read full entries into 1 MiB and fail at about 60 open. `abcd launch reland`, and the lookup the record lint makes when a text cites a record still in review, ask GitHub for 100 open pull requests with every field and read at most 1 MiB. An entry in this repository's list is about 17 KB (measured on 20 of them), so both fail from about 60 open pull requests. `reland` then says that the listing did not parse, since the GitHub client cuts the answer without a word. The lookup's message names the byte limit, and the citation stays refused. Nothing is lost. Read in the code; not run with that many. The lookup since v0.17.0, `reland` since v0.17.1.
