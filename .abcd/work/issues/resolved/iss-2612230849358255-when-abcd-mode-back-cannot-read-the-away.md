---
schema_version: 1
id: "iss-2612230849358255"
slug: "when-abcd-mode-back-cannot-read-the-away"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/end.go"
remedy: "Before writing the closed record over an unreadable record.json, have endRecord move that file aside under a new name, through the store's folder handle, and name it in the note with a warning that queued steps may be in it. Treat a record read only in part the same way. A failed move does not keep the mode on; the note then says there is no copy. Nothing of the old file is printed. The command's page, the CLI help and the brief say as much. A test runs each unreadable case and finds the mode ended and the old bytes in the named file."
resolution: "abcd mode back now renames a record it cannot read to a copy beside the new one, without opening it, and the closing note names the copy; a partly readable record is kept the same way before it is rewritten (TestBackKeepsARecordItCannotReadWhole). Where no copy can be kept, the person's close still ends the mode and says so, and an agent's close is refused with nothing let go. Released in v0.19.2."
impact: fix
shipped_in: v0.19.2
resolved_by:
  commit: "5c6108deb7"
---

abcd mode back kept no copy of an away record it could not read. `endRecord` in end.go wrote an empty closed record over the file, and the note said only that the record could not be read and had been replaced, not that queued steps might be gone with it.

The loss could be of steps that were still whole. Changed permissions, for instance after a restore or a chmod, or a parent folder writable by others, made the read turn the file away while the write went on to replace it. For such a record `abcd mode autonomous` pointed the person at `abcd mode back` without warning them. Only a change from outside brings this about: abcd itself creates the record with access for its owner only.

The finding comes from reading the source; nothing was run. The docs did describe the replacement, whose purpose was that a close can always succeed and never echoes content it cannot trust. None of them called for losing the old file, and by the away mode's spec no queued step is ever dropped. The fault predates December 2026.
