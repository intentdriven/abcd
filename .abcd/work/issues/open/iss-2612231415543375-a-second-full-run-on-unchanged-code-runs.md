---
schema_version: 1
id: "iss-2612231415543375"
slug: "a-second-full-run-on-unchanged-code-runs"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/testreuse/run.go"
remedy: "First step: print a short digest of the PATH that the reused lines got, and say when it differs from the last run's at this commit. Second step: give the reused lines, and no others, a fixed PATH. Its risk: a program found only on the caller's PATH makes its test skip, and Go stores a skip as a pass. So name in the stage's output each program the caller's PATH finds and the fixed one does not. Test: run twice at one commit, with an extra empty folder on PATH the second time. After the first step the output says PATH differs; after the second, every cacheable part replays. See each fail before its change."
---

A second full run on unchanged code runs dozens of packages of the race stage again when the PATH differs in any way, even by a repeated folder. Go puts the exact text of PATH into the key of a stored result for every test that looks up a program. `reusedLineEnv` (`internal/testreuse/run.go`) takes PWD, OLDPWD and GOWORK out of the reused lines' environment but leaves PATH as the caller had it. Seen in three pairs of runs on unchanged code: 53 to 77 packages that had just passed ran again (a count from the logs; a second count gives 55 to 79), against 2 in another repeat with no known PATH change. The mechanism is certain from Go's source. PATH as the cause of these three is very likely but not proven, since no log holds the environment. The time lost was not measured apart from the load; `internal/core/implement/loop` alone took 43 to 48 minutes in each second run. Related: dcn-2612172205510227, dcn-2612180722165227, which ordered a PATH change by hand.

Added 24 December 2026: PATH is not alone. The host's session values reach the reused lines too, and tests look at them: the loop log names `CLAUDE_CODE_SESSION_ID`, the cli log 20 names that start with `CLAUDE`. By Go's source, another session or a plain terminal then runs both again (not seen alone). In `reusedLineEnv`, drop everything the host sets for a session. A list of what to keep is riskier: a forgotten name can make tests skip. Test: set one, require it gone.
