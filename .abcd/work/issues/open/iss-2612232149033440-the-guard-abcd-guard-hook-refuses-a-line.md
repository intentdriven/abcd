---
schema_version: 1
id: "iss-2612232149033440"
slug: "the-guard-abcd-guard-hook-refuses-a-line"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/fixedprogram.go"
remedy: "Step one: where the guard's test proves a variable's program, drop only the guess that it could be any program. A command whose output another command uses in any way keeps today's reading. For the `set --` line, `positionalReading` must keep what is known of each word. Step two needs a recorded decision: let that test hold beside a closed list (`ls`, `git`). Every dangerous line refused today stays refused, shown before and after, also where the value may change, is a shell or `eval`, or the words come from `set --`. Build it after the repair for build wrappers (`./gradlew test`). Test: the lines above, refused today, allowed after."
---

The guard (`abcd guard hook`) refuses a line that keeps a program in a variable, though the same line says which program it is. `P=python3; "$P" "$SCRIPT" "$ARG"` is refused, and so is `P=python3; $P -` with a script in a here-document; with `python3` written out both are allowed. The guard reads the value and still judges the command a second time as if the program were unknown. The reason given, that the line does not fix the program's name, is untrue. In 6,000 random lines of other repositories this caused 24 of 113 refusals. A second small cause: `set -- build ./...; "$GO" "$@"` is refused, although `"$GO" build ./...` is allowed. Writing the program out works today. Seen with `guard check`, none run.

Added 24 December 2026, from a comparison of all the open records with each other: The here-document line in this test is held for a second reason: the lone dash after the variable is read as a command of its own (`namesRedefined`), the subject of iss-2612232149094058. Either step one drops that guess too where the program is proven, or that record is built first; it needs iss-2612232027343666 before it. Test the two lines apart, so that a line still refused shows which of the two holds is left.
