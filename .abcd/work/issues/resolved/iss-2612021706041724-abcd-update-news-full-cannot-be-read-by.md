---
schema_version: 1
id: "iss-2612021706041724"
slug: "abcd-update-news-full-cannot-be-read-by"
severity: "major"
category: "process"
source: "user-observation"
found_during: "update news --full after the v0.17.1 update"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/afterupdate/afterupdate.go"
remedy: "Render the full news for a terminal person: per release, a short coloured summary first (what needs you, checked against this machine, then the few headline changes in one line each), the rest grouped by area and collapsed to one line per change with its record id, markdown rendered as terminal styling rather than printed raw, and the whole paragraph text only on request for a named change; plain output keeps the same structure without colour when the output is not a terminal."
resolution: "update news --full now draws each release as a summary (what needs the person, headline changes) then the rest as new or fixed, one line per change with its record id, styled and fitted at a terminal and plain elsewhere; --change <record-id> shows one change whole"
impact: fix
resolved_by:
  commit: "bd7b4cd94"
---

abcd update news --full cannot be read by a person. After an update across four releases it printed 169 changes as one unbroken wall of plain text: each change is a whole changelog paragraph of up to ten lines written for agents (configuration keys, refusal rules, record ids), with no headings beyond the release line, no grouping by what a change means for the person, no colour, no emphasis the terminal renders (the markdown asterisks and backticks print literally), and no ordering by importance. The two changes marked as needing the person sit in the middle of a release's list in the same type as everything else. The person found it overwhelming and useless. Sibling of iss-2612021704499060, which covers whether a needs-you item applies to this machine at all.
