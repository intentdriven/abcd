---
id: dcn-2612041849378860
slug: a-record-held-under-both-the-old
date: 2026-12-04
---
2026-12-04 — A record held under both the old reservation name (abcd-reserved/<id>) and the new (abcd/reserve/<id>) during the folder transition of dcn-2612021307051685 is one reservation: readers are shown the branch whose tip carries the other's history (equal tips or old-is-ancestor shows the new name, new-is-ancestor shows the old), else the one with the later committer date, the new name on a tie. The other branch is kept in Snapshot.Shadowed, which only the reservation sweep reads, so no count or cap sees the record twice. Grounds: a branch written over the other carries its history, so the other is spent; an older release still writing the old name after the new one exists writes a line the new one lacks, and its later act is the truth a reader needs. Reverse by changing pickTracked in internal/core/claim/folder.go; it is removed with the old read in the later release.
