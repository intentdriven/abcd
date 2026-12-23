---
id: dcn-2612201924197162
slug: the-run-postmortem-draft
date: 2026-12-20
on_auto: true
---
2026-12-20 — The run postmortem draft (itd-2611221049176607) is split off the rules-1218 change onto postmortem-1220 and stays out of the 23 December unattended batch: its seventh review round, the last dcn-2612201902128557 allows, still found a major (the deep-read input folder copies whole session transcripts carrying security findings' text). On its own branch it starts a fresh review cycle; the likely fix is that a deep read gets no transcripts at all. The other three drafts in rules-1218 land without it. Reverse by merging postmortem-1220 back once a fresh pair clears it.
