---
schema_version: 1
id: "iss-2612232223316347"
slug: "the-suggested-answers-of-abcd-ahoy"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lint_summary.go"
remedy: "Where `docs.target` is `skip`, let the summary advise `abcd lint --list`, and let the finding's fix name both ways: add an AGENTS.md of your own, or run `abcd ahoy install --docs-target agents_md`. Keep the rule an error and the default as it is. Change the table in `commands/lint.md` with it. Test, failing first: with `skip` and no AGENTS.md, the summary does not advise the plain install."
---

The suggested answers of `abcd ahoy install` leave AGENTS.md alone (`docs.target` is `skip`), so that abcd does not write its name into a repository unasked. In a repository without an AGENTS.md, `abcd lint` then reports one error, `Conventions file`, exits 2 and advises `abcd ahoy install` (`internal/surface/cli/lint_summary.go`, line 43). Running it again writes no AGENTS.md, so the error stays, also in a pipeline that runs `abcd lint`. Two things clear it: a file of one's own, which `abcd lint --list` and `--json` do name, or `abcd ahoy install --docs-target agents_md`, which neither names. The rule itself is right; only the summary's advice is wrong here. Seen in a new repository, with the second way tried as well. The advice is from v0.18.2; the default and the rule are older.
