---
id: dcn-2612231240371273
slug: a-drive-refuses-its-start-only-where-the
date: 2026-12-23
door: two-way
risk: low
reverse: "Remove the check and its call from the start, its plan row and the lines on the drain page and in the drain chapter."
files: ["internal/surface/cli/drain_drive.go"]
on_auto: true
---
2026-12-23 — A drive refuses its start only where the make file at the commit lanes are cut from cannot hold a preflight target. The start a person types reads the root of the default branch as this checkout last fetched it, never the working folder, since a lane is cut from the branch. It refuses where the root holds no entry named GNUmakefile, makefile or Makefile, in any letter case, or where every such entry is a regular file that was read whole and holds none of: the word preflight, a line that starts with include, -include or sinclude, a rule whose target is a lone percent sign, .DEFAULT, or a call of eval. Anything it cannot read or cannot tell lets the start go on: no default branch, a git that does not answer, a file past 1 MiB, a link, a folder or a submodule under one of those names, more than eight such entries. Where the start goes on without having seen the word, the plan says that the target could not be checked, and why. Grounds: a false refusal of a working repository costs a person the whole drive, while a start let through wrongly costs what it costs today. The reader land uses (hasPreflightTarget) is not reused, because it misses a target that arrives by an include or shares its rule line. Asking make itself was rejected: make runs shell calls while it reads a file, and there is no checkout of that commit to run it in. A drive that starts itself again after an update does not ask again, because a refusal there would read as a failed release and be answered by going back to the older one. The refusal names the branch, says it is read as last fetched, and says what the target must do. The plan and the drain page say the same before the yes. iss-2612231233281485.
