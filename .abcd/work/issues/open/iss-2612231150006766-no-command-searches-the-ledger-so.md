---
schema_version: 1
id: "iss-2612231150006766"
slug: "no-command-searches-the-ledger-so"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/match.go"
remedy: "Add capture find <words or path>, searching open, resolved and wontfix issues, intents, reserved ids and local branches not yet landed."
---

No command searches the ledger, so finding out whether something is already recorded is done with text searches by every agent. capture list has no filter by words or path. The match made at filing (itd-2609212137116617) runs only once the finding is being written, and reads this checkout's open and resolved issues and intents, not branches that have not landed. One review session estimates 5 to 10 minutes for each of about 80 reviewers' briefs, wrote a script that lists every finding filed anywhere, and still found some doubles late. The search for this filing needed five branches and a script of its own. Any project with a ledger of some size has the same, and more so where records wait on unlanded branches.

## Note, 24 December 2026

Filing nine records from the round's reports needed the same again: three trees were searched and then the branch of each hit looked up by hand. The match made at filing compares words with this checkout's open and resolved issues and its intents; it compares no `found_at` and reads no decision (`matchCandidates` in `internal/core/capture/match.go`). Asked for beside the search command: the match at filing also names open issues and decisions that name the same file as `--found-at`, and reads the branches of this repository's other worktrees, each hit with its branch. Whether that match reads records not yet landed waits on the ruling iss-344 names.

## Note, 25 December 2026

Two cases on 25 December in one branch of records: a remedy that a reader proposed went against a recorded decision, and an issue filed on request doubled an open one. Each was found a round later, about 15 minutes in all (estimate). The search asked for reads the decisions as well.

## Note, 26 December 2026

dcn-2612260936408283 settles iss-344's question in favour, so one part of what was asked here on 24 December now has a draft to itself, itd-2612260936345078: comparing a new finding with issues not yet landed. This record keeps the rest, which is a command for searching, and the naming of open records that cite the same file.
