---
schema_version: 1
id: "iss-2612231646097663"
slug: "a-person-who-later-compares-review-sets"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst.go"
remedy: "First, at recording: one line on stderr when a round that is no delta has cause unknown or a reviewer unnamed, naming the missing flags and saying that recording the same returns again with them, before the change lands, fills them in. A note, never a refusal. Then put the flags in the printed command and in the `--record-review` example in `commands/land.md`. Derive the security mark from the reviewer's role where a sheet is read, since the note sends people to record a second time. Test, seen failing first: a pair recorded without flags prints the note, and one with them none; a role given as security later marks the finding."
---

A person who later compares review sets loses hand-run rounds: a cause or a reviewer's role and model left out at recording cannot be read back from the sheet, which keeps only a digest of each return. The command that a refused `abcd land` prints for recording the reviews (`reviewfirst.go`) has no `--cause` or `--reviewer`, and the recording's text says nothing when they are missing. Of 46 hand-run rounds in one account's store on 23 December, 38 had no cause and 24 no role and model. That the printed command causes this is inferred. No command reads a sheet yet. Also, recording again with a security reviewer named updates the role but not the security mark of that reviewer's findings (`WriteRound`). Read in the code; no test was run.

Added 24 December 2026, from a comparison of all the open records with each other: Build this together with iss-2612231240491161. Once --record-review requires --reviewer, a pair without flags is refused, so the test described here cannot pass. Keep the note asked for here for a missing cause, and for a missing reviewer only with --record-round. Put --reviewer into the printed command and commands/land.md in the same change. Test the note on those two cases, and that the printed command is accepted.
