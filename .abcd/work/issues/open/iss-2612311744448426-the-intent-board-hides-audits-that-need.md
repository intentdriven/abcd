---
schema_version: 1
id: "iss-2612311744448426"
slug: "the-intent-board-hides-audits-that-need"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/intent_summary.go"
remedy: "Add a recheck row to the board's Shipped group, and have the audit list show the carrying issue's state, saying that no open issue holds the check where it is resolved or wontfix. Test: an intent with a flagged verdict shows in the board's row; with its issue resolved the list says no open issue carries it."
---

A person cannot see from the intent board which audits left a check owed. intentSummary shows Review owed and has no row for the intents whose ingested verdict failed or could not decide a criterion, which `abcd intent audit` lists as audit owed. That list prints `carried by <issue>` whatever the issue's state, so it calls a check carried when its issue is resolved (iss-2610241551259104) or closed as wontfix (iss-2610241427397332) and no open issue holds it.
