---
schema_version: 1
id: "iss-2612231149570316"
slug: "a-checklist-item-cannot-be-corrected"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/checklist.go"
remedy: "Let checklist set change an item's title, what it waits on and its next look (--title, --waits-on, --next-look), as checklist add takes them."
---

A checklist item cannot be corrected: checklist set changes its state and owner references only. The title, the wait and the next look stay as they were added. Titles often name a commit, so each new head means closing one item and adding another, and the list fills with old heads. Seen by three sessions on 23 December 2026: about 200 to 250 items in one working copy (reported), five items for one branch in one day where one would do, and seven such pairs of calls in one day in another session, about a minute each (estimate). Any project that uses the checklist through more than one version of a change has the same.

## Figures 2026-12-23, fifth round

Another session on 23 December closed an item and added a new one about 15 times, once for each review round, because the title cannot be set.

## Figures 2026-12-25

Three sessions met it again on 25 December (reported). One closed an item and added another three times for a single branch. One added a new item at each new head. One had no way to record that a branch waits for another, and ran nine-minute watches instead. For that last case `--waits-on` needs to take a branch: it takes `pr:<number>` already, but not `branch:<name>`.
