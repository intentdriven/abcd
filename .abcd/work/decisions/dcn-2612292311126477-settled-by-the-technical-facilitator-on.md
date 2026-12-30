---
id: dcn-2612292311126477
slug: settled-by-the-technical-facilitator-on
date: 2026-12-29
door: two-way
risk: low
reverse: "Drop the recovery call and the start marker from the session-start hook; markers left under the transcript store's begun folder are then inert and can be deleted."
files: ["internal/core/history/begun.go", "internal/surface/cli/hook_recover.go", "internal/surface/cli/cli.go"]
rule_texts: none
on_auto: true
---
2026-12-29 — Settled by the technical facilitator on auto: a session that ended without its transcript being stored is saved at the next session start, through the same staging and redaction path as any other ended session, and one line says how many were saved and how many could not be. Grounds: the person has already agreed to each ended session being stored, so saving a missed one asks nothing new, while a report alone would leave the loss to somebody's memory. Where capture does not run there is no marker and no line.
