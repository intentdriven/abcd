---
schema_version: 1
id: "iss-2612232058019949"
slug: "an-agent-in-a-project-built-with"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/unknown.go"
remedy: "Repair it on whole scripts, since no single cause frees one. First the advice: say that the person can run the script, instead of telling the agent to edit a generated file. In `commandNamed` (unknown.go) do not read the word of a `case` arm as a file pattern, and change nothing else there: a hazard spelled in an arm's pattern or body stays refused. The programs held in variables belong to the repair of iss-2612232037339598. Then trace what still refuses such a script, and repair each misreading or settle it in a decision. Test: a short script for each cause, refused today, allowed after; a hazard in an arm's pattern and one in its body, refused before and after; and whole generated scripts judged by hand."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: the releases since at least v0.18.2 refuse the same scripts, so this cut makes nothing worse, and a refusal stops a command and lets none through. Several causes stand in each script, so the repair follows that of the build wrappers (iss-2612232037339598) and needs every table of refused lines and a review of its own. The person can run the script themselves meanwhile."
---

An agent in a project built with autoconf can be refused `./configure && make`, the usual way to build it. Where the guard (`abcd guard hook`) refuses the generated script, it does so each time, also when it is started through `sh` or `bash`. Six generated scripts (autoconf 2.52 to 2.71), judged as text, none run, are refused in a build of 1 November, in v0.18.2 and on 23 December. Not every project built with autoconf is refused. Several causes stand in each script. The guard takes harmless lines, such as a catch-all `*)` arm of a `case` or a program held in a variable, for the start of claude with changed settings, and more refusals follow once these are gone. The advice, to fix the script at that line, means editing a generated file, and the refusal names no way to run the script.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: the releases since at least v0.18.2 refuse the same scripts, so this cut makes nothing worse, and a refusal stops a command and lets none through. Several causes stand in each script, so the repair follows that of the build wrappers (iss-2612232037339598) and needs every table of refused lines and a review of its own. The person can run the script themselves meanwhile.

Added 24 December 2026, from a comparison of all the open records with each other: The repair of the `*)` arm also stands in iss-2612232027343666. Build it there, once, as one condition in `commandNamed`, and start this record after it. Bring this record's two tests along: a hazard in an arm's pattern and one in its body, each refused before and after. What stays here is the advice, the programs held in variables (after iss-2612232037339598) and the search for what still refuses a whole generated script.
