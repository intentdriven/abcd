---
schema_version: 1
id: "iss-2612232322420364"
slug: "a-colleague-s-agent-has-reserved-an"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/workflow.go"
remedy: "In the dry run and in the result of both commands, print one line from the reservations as last fetched: who holds the issue, until when, and how old that view is. Do not refuse: closing is your right. Print nothing for your own copy or for a hold that has run out. Give the refusal for a finished record its own second line: `the record is closed; stop work on it`. Test: the dry run names another person's live hold, and not your own."
---

A colleague's agent has reserved an issue and is working on it. You tidy the list and close the issue with `abcd capture wontfix` or `abcd capture resolve`. Neither the dry run nor the result mentions the reservation, although `abcd <iss-N>` shows it. The agent learns of the close only when it next renews its reservation or pushes. The refusal then begins rightly, `is finished on origin's default branch`, and goes on wrongly: `someone else holds the record, or a file of its footprint, so back off`. Until then the agent works on a closed issue, and if it resolves the issue in its own branch, git reports a conflict that a person must settle. The close reads no reservation (`internal/core/capture/workflow.go:641`). Since v0.14.2, when reservations came. Seen with two people on one shared repository.
