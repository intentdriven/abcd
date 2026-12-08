---
id: dcn-2612042325075359
slug: a-hand-back-s-candidate-wordings-are
date: 2026-12-04
---
2026-12-04 — A hand-back's candidate wordings are kept beside the drain's state, in .abcd/.work.local/run/drain-wordings.json under the hand-back's issue and the time it was routed, the newest 100 hand-backs of the current drain, and not on the hand-back in drain.json; this replaces the storage half of dcn-2612042044296704, and the drain state stays at schema version 5. Grounds: the hooks run the installed release, which reads drain.json strictly to its own schema version, so a new field or a version bump would make it refuse a drain this build wrote; a side file no release reads keeps drain.json inside that release's read bounds. The side file is read strictly, under a 256 KiB cap, and a wording, count or hand-back the drain never writes refuses it; a failed write never fails the move and is said in the hand-back's wrote clause. To reverse: once every supported release reads a drain.json carrying wordings, move the list onto DrainRoute and bump the schema version.
