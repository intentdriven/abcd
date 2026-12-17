---
id: dcn-2612161819107504
slug: the-shell-guard-refuses-an-agent-a-start
date: 2026-12-16
door: two-way
risk: low
reverse: "Give abcd-experiment-start a not_flags group of the help flags in internal/core/guard/defaults/guard.json, have startsWith in internal/core/guard/personacts.go stand down on the same words, and move the help lines back to the allowed cases of TestStartingAnExperimentIsThePersonsAct"
files: ["internal/core/guard/defaults/guard.json", "internal/core/guard/personacts.go"]
on_auto: true
---
2026-12-16 — The shell guard refuses an agent a start of an experiment, and a return to one, with a help flag on the line as without it. Grounds: a help word is not proof of what a command will do, since only the program that reads the line decides that, and no other entry of the registry stands down for one. Nothing is lost: abcd explain experiment and abcd help experiment print the same help, name no start, and stay allowed, as the report does. Settled by the technical facilitator; it narrows what dcn-2612161419456911 left allowed. Serves itd-2612141509467149, spc-2612160118357936 step 9.
