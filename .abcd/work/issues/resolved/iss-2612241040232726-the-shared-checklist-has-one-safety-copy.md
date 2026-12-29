---
schema_version: 1
id: "iss-2612241040232726"
slug: "the-shared-checklist-has-one-safety-copy"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "retrospective of 24 December 2026 on dangerous events"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "Move the list to a file name that older programs do not know, leave at the old name a note that says so, and keep with each write the version before it outside the checkout: the newest twenty, and one a day for a week. One command lists them and brings one back, and the rule that keeps file tools off the list follows the new name. Tests, failing first: a stand-in of the old program cannot reach the new list; after a write that leaves fewer than half the entries, the version before it is still there and one command brings it back."
resolution: "Only part of what the remedy asks is done. Done: the list moved to checklist.live.json, and a folder now stands at checklist.json: the save of an earlier abcd cannot put its file there, so it stops before it reaches the last good copy. Not done: no earlier version of the list is kept and no command brings one back, so the list still has one copy; iss-2612251942334128 holds that work, at minor, and iss-2612251942351684 the copies a merge leaves and an entry removed by hand."
impact: fix
resolved_by:
  commit: "d5fb9b99b9"
---

The shared checklist has one safety copy, and a program that destroys the list replaces the copy too. `abcd checklist` writes `checklist.json` and then the same bytes to `checklist.last-good.json` (`internal/core/checklist/store.go`), and keeps no earlier version. A build days old that met a list a newer one had written replaced both: about 1,180 entries went on 21 December 2026 and about 760 on 23 December, and on 22 December about 48 were gone for some minutes until they were put back. The repair in v0.19.2 (iss-2612210147010741) makes a program refuse such a write, but only a program that holds the repair: an older copy still writes. The declined record iss-2612111654562810 answers an older program with an update; it concerns the settings file, where the older program only stops, while here it replaces the data. Neither covers an older copy still on the computer, or a way back once the list is replaced.
