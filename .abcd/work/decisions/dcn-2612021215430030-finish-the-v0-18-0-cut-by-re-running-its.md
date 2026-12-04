---
id: dcn-2612021215430030
slug: finish-the-v0-18-0-cut-by-re-running-its
date: 2026-12-02
---
2026-12-02 — Finish the v0.18.0 cut by re-running its failed macOS jobs, rather than leaving it for the 2026-12-03 01:00 cut. Grounds: its changelog section is already on main (PR #1960), so a release run that never tags would leave v0.18.0 to be tagged by a later merge's release run on a different commit; verify passed, and only runner loss and one flaky test (fixed on its own branch) stand in the way. The 01:00 cut is the first weekly one and carries what lands after this tag. Reverse: before the tag, cancel the re-run and release the rel-v0.18.0 reservation; after it, nothing to reverse.
