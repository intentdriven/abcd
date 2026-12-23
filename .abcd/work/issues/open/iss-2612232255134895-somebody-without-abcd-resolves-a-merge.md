---
schema_version: 1
id: "iss-2612232255134895"
slug: "somebody-without-abcd-resolves-a-merge"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/repolint/rules.go"
remedy: "Add one rule, `record-integrity`, that reads the issues and the intents with the readers the commands use, and reports each refused record and each id held twice as an error, with the reader's own reason. Skip it where a repository has no records. A repository that runs `abcd lint` in CI and holds a damaged record will then fail, which the release note should say. Test the three cases above, one double id, and one clean ledger. This also serves iss-2612232223212887."
---

Somebody without abcd resolves a merge by hand and commits an issue record with conflict markers in it, writes `severity: high`, or moves a record to `resolved/` without its resolution. `abcd lint` then reports `0 findings`, `Conforms to the conventions`, exit 0. None of its seven rules judges an issue or an intent as a record (`internal/core/repolint/rules.go:6`), while `commands/lint.md` calls it the one check, says that a repository without findings conforms, and offers it for CI. So the damage reaches everybody unseen. `abcd capture` does count the record as skipped and `abcd capture list --skipped` names it with the reason, so nothing is lost once somebody looks. All three cases were tried. An id in two status folders gives the same clean lint and is recorded in iss-2612232223212887. The page has made the claim since v0.4.2, the terminal line since v0.18.2.
