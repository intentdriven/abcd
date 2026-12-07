---
id: dcn-2612071815383521
slug: the-abcd-lint-docs-summary-names-a-rule
date: 2026-12-07
door: two-way
risk: low
files: ["internal/surface/cli/lint_docs_summary.go"]
on_auto: true
---
2026-12-07 — The abcd lint docs summary names a rule family in a row and in a --show command only when it is a plain word (^[a-z0-9][a-z0-9_-]*$); findings of any other family are counted under one Other rules row whose command, and the Run line, is abcd lint docs --list. A rule id comes from .abcd/docs-lint.json, which the loader does not shape-check, so an id such as x; touch pwned # would otherwise print a pasteable command. The loader stays as it is. No issue record is filed: the summary came in with rules-1207 in the style-1207 batch and never reached a release, so the fix commit is the whole record.
