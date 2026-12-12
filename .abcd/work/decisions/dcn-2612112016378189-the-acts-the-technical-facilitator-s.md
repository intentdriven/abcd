---
id: dcn-2612112016378189
slug: the-acts-the-technical-facilitator-s
date: 2026-12-11
on_auto: true
---
2026-12-11 — The acts the technical facilitator's auto grants read facilitator.mode as the merge gate does (dcn-2612111730178396, fix round on 532d8e0491): abcd embargo triage, for the technical facilitator's name, and abcd guard settings read it from origin's default branch fetched at the time (landing.ReadFetchedDefault), never from a ref this checkout holds, and a read that fails counts as human; the triage's dry run and real run read it on the same path. The off-auto refusal of --by technical-facilitator is a mistake filter, not a boundary, since --by is free text: it also catches the name's obvious spellings (any case, spaces, underscores or dots for the hyphen, a leading the, tf), and the pages say so. Grounds: these are the first uses of the mode that grant an act, and the codebase already holds that such a reading must not come from refs an agent can move (git update-ref, git remote set-head). To reverse: point fetchedDefault in internal/surface/cli/guard_settings.go back at landing.AutoForSessions, and narrow embargo.IsFacilitatorName.
