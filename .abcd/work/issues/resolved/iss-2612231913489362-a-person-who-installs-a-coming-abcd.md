---
schema_version: 1
id: "iss-2612231913489362"
slug: "a-person-who-installs-a-coming-abcd"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/owned_copy.go"
remedy: "Raise `maxBinaryArtefactBytes` to the 256 MiB that `internal/core/update/update.go` allows a release, best as one shared constant, and correct its comment, which says about 11 MB. Reading as a stream cannot replace the two reads in `apply.go`, since install writes exactly the bytes it checked. What passes anew is a file of 64 to 256 MiB whose checksum is the recorded or attested one; an endless or planted file is still refused. Test, failing first: a recorded file of 65 MiB, sparse, counts as abcd's own. As a second step, a release check that fails when a built program passes three quarters of the limit."
resolution: "The read that installs, adopts, uninstalls and recognises abcd's own program now takes 256 MiB, the limit a release download has, from one shared constant; a test holds that a recorded 65 MiB file is abcd's own and a file past the limit is refused. The release check at three quarters of the limit is filed as iss-2612231922129546."
impact: fix
resolved_by:
  commit: "765167e6fb192d2a23ea0c8888f62bb1339979ff"
---

A person who installs a coming abcd release through the plugin on an Intel Mac, and soon after on Intel Linux, gets no command on PATH: `abcd ahoy install` refuses with `could not read the cached release artefact`. Where a command is already there, install calls it one abcd does not own and says to remove it, and uninstall leaves it. The cause is `maxBinaryArtefactBytes`, 64 MiB (67,108,864 bytes): every read that installs, adopts or recognises abcd's own program goes through it. The Intel Mac program was 62,749,792 bytes in v0.19.1 and 65,278,176 in a build of 23 December. At December's growth it passes the limit from 28 December, Intel Linux from 31 December, Apple silicon in January. `abcd update`, the hooks and the guard keep working. The limit is in every release since v0.6.2. The sizes are measured, the dates calculated, the effect read in the code.
