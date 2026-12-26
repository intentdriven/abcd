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
remedy: "Have abcd lint outbound judge its text against both banned-names layers with the reader the pre-commit hook uses, reporting the entry's key and never its pattern, and say so in one line where the private layer is absent. The commit-msg hook and the forge-text guard then cover it, as both already call that check."
---

A branch's commit messages are read against the private banned-names list in one place, withheld in internal/core/landreview/landreview.go, before abcd land review sends them to a provider; otherwise neither a commit message nor a pull-request text is checked for a name on that list. The pre-commit hook refuses a staged file that holds one, but the commit-msg hook and abcd lint outbound judge a message only for session links, tool footers, quoted people and issue ids. So a name kept out of every file can still reach the public history through a message, where only a rewrite takes it out.
