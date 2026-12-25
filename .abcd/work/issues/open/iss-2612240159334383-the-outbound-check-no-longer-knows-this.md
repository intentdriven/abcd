---
schema_version: 1
id: "iss-2612240159334383"
slug: "the-outbound-check-no-longer-knows-this"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/check.go"
remedy: "For the published list, ask GitHub only for the id and the state (`gh api --jq`) and decode the objects one at a time. Keep refusing when the answer is cut, fails or has another form, and let the note say when it was cut. Leave `MaxOutputBytes` as it is. Test, seen to fail first: a stand-in for `gh` that answers two pages of 600 KiB with full text and honours `--jq`. An id on the second page passes; one on neither page is still refused."
---

The outbound check no longer knows this repository's published advisory ids once their list passes 1 MiB. `abcd embargo check` refuses an advisory id that no store on the computer holds, unless GitHub lists it among this repository's published advisories. To find out, `publishedOnGitHub` in `internal/core/embargo/check.go` asks for every published advisory with its full text, although it uses only their id and state. The GitHub client keeps the first 1 MiB of an answer (`MaxOutputBytes` in `internal/core/github/github.go`). A longer list cannot be read, so none of its ids counts as published. Each one in a branch or a text is then refused, and the note says that GitHub could not be asked, which is not the cause. The list grows with every published advisory. `--allow` with the id lets a single one through. A computer without a store is not affected. Since v0.16.0. Read in the code; not tried.
