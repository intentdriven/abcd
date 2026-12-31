---
schema_version: 1
id: "iss-2612231347357049"
slug: "messages-unchecked-for-private-names"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "idea verdicts of 2026-12-23"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lint_outbound.go"
remedy: "Have the outbound check that every caller shares judge its text against both banned-names layers, reading the private one as the pre-commit hook does, reporting the entry key and never its pattern, and saying in one line where the private layer is absent. Have the load report mask and scripts/check-reviews.sh read the main checkout list too in a linked worktree. Tests, seen failing first."
---

A branch's commit messages are read against the private banned-names list in one place, withheld in internal/core/landreview/landreview.go, before abcd land review sends them to a provider; otherwise neither a commit message nor a pull-request text is checked for a name on that list. The pre-commit hook refuses a staged file that holds one, but the commit-msg hook and abcd lint outbound judge a message only for session links, tool footers, quoted people and issue ids. So a name kept out of every file can still reach the public history through a message, where only a rewrite takes it out.

## Which checks read which layer

Read in the code on 2026-12-30; none of these paths was run.

The private layer is read by these, each in the checkout it runs in and, in a linked worktree, in the main checkout too:

- the pre-commit hook and, through it, the pre-merge-commit hook, over staged files, both in this repository's `.githooks` and in the hook `abcd ahoy` lays down;
- the clearing of what `abcd land review` sends to a provider, commit messages included;
- the checks on the text of an advisory and on its closing text (`internal/core/embargo`);
- the gate on memory notes (`internal/core/memnote/gate.go`).

Two read only the list of the checkout they run in: the masking of process names in the load report (`scrubOwnNames` in `internal/core/implement/load.go`) and `scripts/check-reviews.sh`.

The public layer (the `names/` bans in `.abcd/docs-lint.json`) is read by `abcd lint docs`, and by the site render check and the README check of `abcd ahoy` over their own text.

`scanner.CheckOutbound` reads neither layer, so the gap is wider than `abcd lint outbound` and the commit-msg hook: the forge-text rule of the guard, the pull-request bodies `abcd land` and the build loop compose, the release-cut ingest and the reservation messages call the same check.
