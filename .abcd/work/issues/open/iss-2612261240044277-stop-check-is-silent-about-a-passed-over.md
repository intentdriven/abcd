---
schema_version: 1
id: "iss-2612261240044277"
slug: "stop-check-is-silent-about-a-passed-over"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "settling what the reviews of the drop tips change left"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Note a passed over list file in the stop reading, as a passed over tips file is noted"
refines: [iss-2612230853262038]
---

The stop check says nothing where the checklist was read with one of its files passed over, so a branch dropped only in that file counts as owed again with no reason given, and the behind note asks for references that file may already name
