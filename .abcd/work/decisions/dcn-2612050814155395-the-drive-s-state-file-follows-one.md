---
id: dcn-2612050814155395
slug: the-drive-s-state-file-follows-one
date: 2026-12-05
---
2026-12-05 — The drive's state file follows one version rule, written into DriveStateVersion's comment: a field added raises the version by one, and a reader takes a field only from a file of a version that writes it, so a version 1 file carrying a checkout block reads as a drive with no block and the rest of the value as stored. Grounds: spc-2611251808377435 step 6 has a file of the version before read as a drive with no block and leaves the treatment of a stray block to the file's rule, which said nothing of fields; the reader already passed over fields it did not know, so ignoring is the reading closest to what it did, and it costs no state line. Reverse by refusing a file of an earlier version that carries a field its version did not write, naming the field, as the run state's rule does.
