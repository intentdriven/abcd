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
