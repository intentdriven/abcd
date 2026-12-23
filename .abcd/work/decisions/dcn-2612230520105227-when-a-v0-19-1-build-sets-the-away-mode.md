---
id: dcn-2612230520105227
slug: when-a-v0-19-1-build-sets-the-away-mode
date: 2026-12-23
on_auto: true
---
2026-12-23 — When a v0.19.1 build sets the away mode over a record this build wrote, the new record does not take the earlier record's sentinel or home-folder watch. The settled steps are carried (the printed marker on settled.json). A record an agent's session closed and the person has not acknowledged is named on the new record, with the number of open steps it held and the classes they were queued under, before this build writes extras.json over. One limit stands: where the person's own ending of the mode is cut short after it wrote settled.json marked printed and before it wrote record.json, and a v0.19.1 build then sets the mode, those settled steps are not carried to the new record. Grounds: for the sentinel and the watch, a v0.19.1 set either carries an unclosed record or starts fresh over a closed one, and carrying a stale watch into a fresh record would raise false alarms for folders the person has since removed. A carry fingerprint (an open step or hand-back in record.json matching extras.json) would catch most carried records in about fifteen lines, but misses a record with no open steps, and the loss is bounded to one older-build set. Reverse by adding that fingerprint check in internal/core/autonomy/split.go.
