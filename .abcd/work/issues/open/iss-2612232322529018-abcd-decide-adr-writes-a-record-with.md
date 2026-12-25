---
schema_version: 1
id: "iss-2612232322529018"
slug: "abcd-decide-adr-writes-a-record-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decide/accept.go"
remedy: "Refuse, exit 2 and nothing written, while a section still holds the template's own line, naming the sections. Compare with the exact text the mint writes, kept in one place for both, so that no wording of a person's own is ever refused. Add the case to the refusals in `commands/decide.md`."
---

`abcd decide --adr` writes a record with four sections that hold only questions, such as `What forced the decision?`, and says to write them before accepting. `abcd decide accept <adr-id>` does not look at them (`internal/core/decide/accept.go:80`). Run directly after the mint it sets `status: accepted` and `accepted_by: the person`, exit 0. The record then counts as a decision in force that says nothing, and `abcd lint` has no finding. `abcd intent plan` does refuse an intent whose criteria are still the template's. An agent has to skip a step it was told, and the sections can be filled in later, so this is a small matter. Since v0.18.0, the first release with `decide accept`.
