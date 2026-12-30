---
schema_version: 1
id: "iss-2612301318543235"
slug: "the-rule-on-files-is-not-asked-when-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that joins connected reviews and Codex places in a build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "Ask the rule on files before the reviewer route is sent a build's review, and where it fails leave the review with the host's agent and name the cause as the fallback."
---

The rule on files is not asked when the review the host would run is handed to RepoPrompt. Where a setting changed mid-run sends the last open review of a round there after both outside reviews are out, the round is judged with no reviewer that opened the repository's files, and nothing says so. What is sent to the outside reviewers does not change. One outside review is enough for this, where the other place was freed by taking the connected review setting out.
