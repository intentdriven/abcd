---
schema_version: 1
id: "iss-2612231532203879"
slug: "a-person-who-runs-no-further-abcd-drain"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Correct the sentence in `commands/drain.md` and the drain brief, and record in a new decision the corrected cost of dcn-2612120719577712: the copy goes at the next drive's start a day or more after its last drive ended. Do not add the removal to `abcd sweep` or the session start as it stands: a profile's settings still name the copy after the drive, and removing a copy that is still named breaks that profile (iss-2612130557300598). Add it only with that fix. Words only, so no test."
---

A person who runs no further `abcd drain --drive` keeps the last drive's copy of abcd, about 56 MB, in `~/.abcd.noindex/run/drive-bin/`, although `commands/drain.md` says a copy goes once no drive holds it and a hold outlasts its drive by a day. A drive's end only marks its hold. The removal, `removeDeadCopies`, is called only from `RunFromCopy`, at the start of a later drive, and `abcd sweep` does not know the folder. Seen on 23 December: one copy of 55,658,898 bytes, ten days old. It does not grow without further drives and breaks nothing. Read in the code and the folder; no test was run.
