---
schema_version: 1
id: "iss-2612231016248365"
slug: "a-refusal-and-the-drive-s-waits-repeat"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "security review of the quoted text in the loop's lines, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/refusal.go"
remedy: "Quote the text where a refusal is composed, not where it is printed: one helper in the loop package that redacts the home directory, masks, then quotes an error's words, used wherever a reason joins err.Error() to abcd's own sentence. A reason that is wholly abcd's stays bare. Quote the reported model in the agents list with modelSaid. Keep the prefixes and endings other code matches (preflightFailed, finalNotThisLanes, the reason a stuck lane's hand-back ends with), and test one refusal of each source."
---

A refusal and the drive's waits repeat other programs' text unquoted, so a line does not show where abcd's own words end. A refusal's reason is printed as it stands by Refusal.Error in internal/core/implement/loop/refusal.go and by the run record's refused and waits lines in stuck.go, and it can hold what git, a repository's hook or the forge wrote to stderr, joined to it where the refusal is composed (land.go does so for the landing's commit, its push and its arming). The drive's waits, its passes over an issue and its set-aside lines in terminal.go repeat the same reasons, and the agents list in internal/surface/cli/agents_summary.go prints the model an agent reported. The lines about a stuck, dropped or handed-back lane quote the lane's reason already, but not an error they add: terminal.go prints why a lane could not be dropped, and reservation.go words a failed release with git's error, which hand-back lines then carry. The notes on a pull request in the merge queue (queue.go) put the forge's words in brackets or after a colon with their quote marks made single, but not in quotes, except a failed check's name, which is quoted, and except a lost network's error and the merge gate's reason, which keep their quote marks. An odd double quote in git's own error can also hide a drive's whole reason: the filter that leaves out a host session's command keeps a quoted text whole, so a quote left open runs to the end and goes with the command after it (the refusals of a failed fetch and of a worktree or branch removal in land.go); the log keeps the line.
