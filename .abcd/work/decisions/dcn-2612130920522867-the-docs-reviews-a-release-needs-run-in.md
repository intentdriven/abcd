---
id: dcn-2612130920522867
slug: the-docs-reviews-a-release-needs-run-in
date: 2026-12-13
on_auto: true
---
2026-12-13 — The docs reviews a release needs run in the days before the cut, not on cut day (iss-2612130843507901), on the technical facilitator's ruling on auto. The docs-currency review and the brief-surface cross-check are LLM work the host runs, and CI holds no model keys, so no CI job runs them. abcd keeps the commit the last of those two reviews read, which is the newest receipt directory under .abcd/work/reviews/ that holds both and that the branch reaches. Once a merge on the default branch has touched .abcd/development/brief/, commands/ or docs/ since that commit, the board (bare abcd) and the launch ship --dry-run preview name the docs review as owed, with the command that starts it: abcd launch receipts --carry <that commit>, which names what each reviewer reads again and carries a receipt whose reads did not change. A review run ahead of the cut commits its receipts for the commit it read, and the cut carries them forward, so cut day reviews only what changed since.
