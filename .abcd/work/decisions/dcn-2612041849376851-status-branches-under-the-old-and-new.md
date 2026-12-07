---
id: dcn-2612041849376851
slug: status-branches-under-the-old-and-new
date: 2026-12-04
---
2026-12-04 — Status branches under the old and new names share one local state directory and are deduplicated by commit: the intake keeps announcements by commit sha, so an announcement held under both names (a new branch carrying an old one's history) is shown once, and the per-name branch cap counts distinct names. Read marks stay keyed by the full ref, so a name's new branch starts from the marks its own reads set. Grounds: no reader may double-count a family held under both names; keying by commit needs no new state. Reverse by giving legacyStatusBranches its own stateDir in internal/core/claim/announce.go.
