---
schema_version: 1
id: "iss-2612232247380530"
slug: "you-pack-a-project-whose-decisions-were"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/graveyard_abandoned.go"
remedy: "Read the status from the header or, where the header has none, from the first line under a `Status` heading. Compare its first word with `superseded`, `deprecated` and `rejected`, say which it was, and keep the line as evidence, cleaned like other text. Take no status from other prose. Accept `Considered Options`. For trade-offs, read the usual decision folders too, or name only the folder searched. Test first: the six forms are found, and an accepted decision with `Supersedes 1` below its status is not."
---

You pack a project whose decisions were written with a common tool. Where one replaced another, the old file says `Superseded by 2` under a `Status` heading, or `status: superseded by ADR-0002` in its header. `gvSupersededADRs` (`internal/core/lifeboat/graveyard_abandoned.go:141`) knows only the exact value `superseded` and a `superseded_by` field, and it reads `deprecated` and `rejected` in no form. Of six decisions given up in such ways, one was found. `graveyard/abandoned.json` is what the page calls `what the record itself declared dead`, and the agent that writes the lessons may cite only the two graveyard files. The heading `Considered Options` is missed too, while `Options Considered` is read. For trade-offs the coverage says that it searched `ADR alternatives-considered sections wherever ADRs live`; it looks only in abcd's own folder. The decisions themselves are packed whole. In releases since v0.2.0. Seen in one small repository.
