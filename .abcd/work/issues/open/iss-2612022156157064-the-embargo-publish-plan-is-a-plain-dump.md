---
schema_version: 1
id: "iss-2612022156157064"
slug: "the-embargo-publish-plan-is-a-plain-dump"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/embargo.go"
remedy: "render embargo publish as a summary block (to publish, held back by reason, next step), group the left-out advisories under one heading per reason with the action stated once, colour the groups only on a colour-capable terminal honouring NO_COLOR, and set the approve command apart on its own line; leave --json unchanged"
---

The embargo publish plan is a plain dump the person found hard to read: twenty lines of the same shape, each advisory carrying its id, record id, a twelve-character fix sha, a parenthetical about the store and an affected-range line, with the advisories that will be published and the ones left out in one undifferentiated list, the reasons for leaving one out repeated in full on every line, and the approve command buried at the end after a 64-character digest. A person deciding whether to publish needs a summary first: how many go public, how many are held back and why, grouped by reason (not yet fixed; description names another embargoed advisory, with which one and what to do), then the approve command, set apart. Colour should mark the three groups on a terminal, with the plain text unchanged when output is not a terminal or NO_COLOR is set.
