---
id: dcn-2612071618521758
slug: the-checklist-lab-embargo-and-banlist
date: 2026-12-07
on_auto: true
---
2026-12-07 — The checklist, lab, embargo and banlist summaries name no command whose own output is still printed outside the summary renderer (lab record, harvest, preflight, sweep and mint; embargo intake and fixed; banlist add and migrate; checklist add and show), because TestSummaryNamedCommandsWriteThroughTheSummary refuses a summary that names one and its pending list only shrinks. The embargo listing therefore drops the per-advisory record-a-fix command and the no-store hint names the first intake in words. Grounds: the audit ratchet that every named command draws through the summary. Reverse by converting those verbs' writers and putting their commands back as group sub-lines and Run lines.
