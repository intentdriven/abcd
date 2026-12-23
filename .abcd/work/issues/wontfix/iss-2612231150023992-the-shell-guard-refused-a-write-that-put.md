---
schema_version: 1
id: "iss-2612231150023992"
slug: "the-shell-guard-refused-a-write-that-put"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/facilitatorstore.go"
remedy: "Name in the refusal the setting the guard saw in the write, and treat a file put back to the default branch's own content as no change."
wontfix_reason: "The refusal seen came from the rule for the person's own settings file, which did not fit the write; that is iss-2612231417031348. That a person types a change of the project's settings file is dcn-2612231246173990."
---

The shell guard refused a write that put .abcd/config.json back to exactly what the default branch holds, a list of reviewers. Its message spoke of the person's own settings file and of facilitator.mode, and the write touched neither. This is a wrong refusal: restoring the reviewed content changes no setting. Seen once, on 23 December 2026, while a combined landing was prepared; the step was left for the person, so the landing waited (the time lost was not measured). The rule on who may change settings needs a decision before this is changed. Any project that abcd manages keeps its settings in that file and can meet the same when it undoes a change to it.

## Grounds

- declined: the refusal seen came from the rule for the person's own settings file, which did not fit the write; that is iss-2612231417031348. That a person types a change of the project's settings file is dcn-2612231246173990.
