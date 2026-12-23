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

Nothing checks a commit message or a pull-request text for a name on the private banned-names list. The pre-commit hook refuses a staged file that holds one, but the commit-msg hook and abcd lint outbound judge a message only for session links, tool footers, quoted people and issue ids. So a name kept out of every file can still reach the public history through a message, where only a rewrite takes it out.
