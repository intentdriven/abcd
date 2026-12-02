---
schema_version: 1
id: "iss-2610262038029972"
slug: "the-glossary-intent-makes-status-the-now"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "abcd intent consistency, finding 767 of .abcd/work/reviews/2026-10-26-consistency/00-summary.md"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/38-announce.md:116"
remedy: "Ruled 2026-10-27, the recommended answer accepted (dcn-2610271112330536): Does the Now / Next / Later view keep the word status now that /abcd:status names a different verb? Answer A: keep the word and add a disambiguating note to the record-families row and the status chapter (recommended: the status object in the board's JSON is a shipped surface, so renaming is breaking). Answer B: rename the view."
related_intents: [itd-2609211913453478]
finding_ref: cfk-4a22f2628632543f
---

The glossary intent makes status the Now / Next / Later record family; the announce chapter's abcd status is the reader of announcements.

A naming conflict (severity minor) found by the cross-document consistency pass.

- End A: `.abcd/development/brief/04-surfaces/38-announce.md:116` — "the reader, `abcd status` and the prompt hook's block"
- End B: `.abcd/development/intents/shipped/itd-2609211913453478-one-page-in-the-glossary-maps-abcd-s.md:39` — "one row per family, intent, spec, step, bundle, issue, release, status (Now / Next / Later)"

itd-2609211913453478 puts status on the record-families page as Now / Next / Later, the block the bare board renders. 38-announce.md names abcd status as the reader of the fixed-form announcements posted on the shared remote, and 37-reserve.md has it show the release holds as well. One word names the computed board block and also a separate verb that lists other sessions' announcements, so a reader who looks up status in the glossary runs a verb that does not show it.

Evidence: `.abcd/work/reviews/2026-10-26-consistency/00-summary.md`, finding 767.

Carried over from iss-2610262038254260 when it was closed as a duplicate: the status chapter (04-surfaces/39-status.md:3) opens with /abcd:status as the people's view of what everyone else is doing (announcements on abcd-status/* branches, reservations, releases being cut, and the prompt hook's STATUS block), while the record-families row (glossary/core/record-families.md:28) defines status as Now / Next / Later from the shelves, the gate and the build's state. The duplicate proposed renaming that row once the board rename lands (iss-2610150726321422, the status board becoming the dashboard) and qualifying it as the status board view until then; the ruled answer here keeps the word with a disambiguating note in both places, and the board rename stays with its own record. The consistency pass of 2026-10-26 filed it as finding 794 (cfk-c18ad121f15699d8). iss-2610262037080548 and iss-2610262041006295, closed earlier as duplicates of iss-2610262038254260, rest on this record now.

Carried over from iss-2610262044295915 when it was closed as a duplicate: the shipped announce intent (shipped/itd-2609151838312703-sessions-announce-what-they-are-doing.md:120) makes abcd status the people's view of what everyone else is doing: announcements, who holds which reservation and any release being cut (C8, C16). Renaming the status board to the dashboard renames neither the status block nor the glossary family, so the clash outlives that rename. The duplicate's ruling of the same day reached this record's answer, keeping both and adding a status-block-versus-abcd-status note to the glossary, because renaming the family would touch the glossary, the site's Status page, the status-block package and the json key for little gain. The consistency pass of 2026-10-26 filed it as finding 1210 (cfk-736aec2f98b40512).
