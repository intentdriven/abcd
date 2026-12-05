---
id: dcn-2612050217329618
slug: the-dashboard-s-next-release-tile-reads
date: 2026-12-05
---
2026-12-05 — The dashboard's Next release tile reads the dry run's report through launch.ReadLatestPreview, which returns a summary rather than the report: the version only in a release number's shape, the verdict only as clear or refused, the refusals and warnings as counts, and the cut as the shape check keeps it, with any reason a cut was not read replaced by the one fixed sentence the dry run itself writes. It reads every checkout of the project (the main checkout and each linked worktree git lists) and takes the newest report, since the dry run writes into the local tier of whichever checkout ran it. Grounds: the board shows only fields of a known shape, so a report laid by another hand cannot put a path or a sentence on it, and a release checked from a lane's worktree is still this project's next release. To reverse: return the whole report again and read the main checkout alone; the tile would then miss a check run from a worktree.
