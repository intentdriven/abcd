---
schema_version: 1
id: "iss-2612230245115188"
slug: "the-commit-check-for-issue-numbers-rs004"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/check-issue-resolution.sh"
remedy: "When such a line names the issue but has the wrong form, say so: the line holds issue ids only, separated by commas, with nothing after the last one. Keep the present words for a line that also names another kind of record. Add cases for a full stop at the end and for ids joined by and to check-issue-resolution-cases.sh."
---

The commit check for issue numbers (RS004 in scripts/check-issue-resolution.sh) can refuse a message without saying why the line that is there does not count. A line that starts with Refs: or Resolves: and ends with a full stop, or joins two ids with the word and, is not accepted, and the refusal then asks for the very line the message already has. iss-2612111000540232 added a reason for one case, an issue named beside a decision. The open iss-2611252207514940 asks to change how a line that mixes kinds of record is treated, whose words this one keeps, so read both before building either.
