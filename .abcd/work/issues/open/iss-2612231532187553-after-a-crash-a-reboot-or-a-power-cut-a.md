---
schema_version: 1
id: "iss-2612231532187553"
slug: "after-a-crash-a-reboot-or-a-power-cut-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drivestate_read.go"
remedy: "Store the end, the resolved profile and the cap as fields in `drive-state.json`, never a finished command, and let `stoppedUnheard` compose the act with `DriveResumeCommand` while the end is still ahead. This keeps the command composed and never read from a file (dcn-2612112046586048), and masked as today. The account's running-drive record is no safe source, since `abcd update` deletes a dead drive's record. Test, seen failing first: a working value whose process is gone, with those fields, reads `you: run ... to go on`, and `needs a look` once the end has passed."
---

After a crash, a reboot or a power cut, a person is not told by `abcd implement status` or the facilitator's view of `abcd` which command carries the drive on to the same end: both read `you: needs a look`. A drive stores that command as its next act only when it ends by itself (`showEnded`), and `stoppedUnheard` clears the act of a drive that is gone. Where the board is drawn, the command was shown only there and in its help. It remains in the drive log's restart line. A bare `abcd drain --drive` still takes up the interrupted runs, but its end is a new one, and the cap and a typed profile are not carried. `abcd implement resume` names another way on, `--take <run>`. Read in the code; no drive was started and no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: As written, the command composed after a crash prints the whole cap again, which is the fault in iss-2612231532198939. Build the two together: also store the number of lanes opened, write it at each opening, and pass only what is left of the cap. Where nothing is left, say that the cap is used up, never --max 0. Test: cap 3, two lanes opened, the process gone; the command ends with --max 1.
