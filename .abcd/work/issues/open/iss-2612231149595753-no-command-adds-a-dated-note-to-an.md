---
schema_version: 1
id: "iss-2612231149595753"
slug: "no-command-adds-a-dated-note-to-an"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/remedy.go"
remedy: "Add capture note <iss-N> \"<text>\", which appends a dated section to the record and changes nothing else."
---

No command adds a dated note to an existing record. When a finding is already recorded and new figures or a second sighting arrive, an agent edits the file or writes a small script that appends and checks that nothing else changed. One review session added 12 notes this way, a few minutes each (estimate), and this filing needed two more. capture remedy rewrites only the proposed fix, and filing many records at once is iss-2611101320265526. Any project that keeps an issue ledger with abcd has the same, most after a review or an audit.

## Figures 2026-12-24, sixth round

On 23 December 47 dated notes were placed by a script (counted).
