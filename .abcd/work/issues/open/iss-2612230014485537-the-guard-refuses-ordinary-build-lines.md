---
schema_version: 1
id: "iss-2612230014485537"
slug: "the-guard-refuses-ordinary-build-lines"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/dirwalk.go"
remedy: "In the case for an unknown command word in guard/dirwalk.go (about line 821), mark the place as unknown only: set unfixed, and neither swapped nor next.shadowed. A line that defines a function needs nothing extra, because lineShadowsFromStart already starts it as shadowed. Do not keep the stronger marking for a command with two or more operands, since most of the ordinary lines have that many. Say in commands/guard.md that a command held in a variable is not read as zsh's two-word cd. Add rows that must stay refused, each seen refused before the change and after it: an unknown command word and then a write to a relative path on a line that names abcd's home folder together with its lab store, as the refusal words it, and the same on a line that defines a function. Add lines such as the one above, \"$GO\" build ./... && touch built and $EDITOR notes.md; date > stamp.txt as allowed rows. Correct the row in unknownsites_test.go or commands/guard.md, whichever then differs from the code, and run every lab-matrix table of refused lines before landing."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: the refusal is rare (7 of about 35,000 shell lines read in another repository, none of about 88,000 in abcd's own), it stops a command and lets none through, and the same command with a full path for the file gets past it. The repair makes a guard rule less strict, so it is made as a change of its own, with a review of its own and every table of refused lines run, not in the last hours before a cut."
---

The guard refuses ordinary build lines in any repository as a write into a lab's records. It happens when a command's name is held in a variable the line does not fix and a later command on the line writes to a relative path, for example "$PYTHON" -m pip install -r requirements.txt && "$PYTHON" -m pytest > test.log. No lab need exist, and the line names none. The refusal blames a cd, an eval or a source that is not on the line, so the agent is told to mend something that is not there. The guard treats the unknown command as one that may have changed the folder, for the rest of the line, even after a cd to a full path. The page says such a word only leaves the place unknown, which would not refuse a line that names nothing. It came with d077167fcf and is in every release since v0.19.0. It was rated major at first and is minor since 24 December 2026 (dcn-2612240935021206): it is rare, no work is lost, and the way out it names works. It is rare but real. In another repository on the same computer, 7 of about 35,000 different shell lines from the ten weeks before the rule existed would now be refused for this reason, all of them ordinary work. None of about 88,000 December lines in abcd's own repository would be. Repeating the command with a full path for the file gets past it.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: the refusal is rare (7 of about 35,000 shell lines read in another repository, none of about 88,000 in abcd's own), it stops a command and lets none through, and the same command with a full path for the file gets past it. The repair makes a guard rule less strict, so it is made as a change of its own, with a review of its own and every table of refused lines run, not in the last hours before a cut.

## Note, 25 December 2026

A default given on the line brings the same refusal. Tried as text only, never executed, by `abcd guard check --command` on the tree of f1ee053869, `GO="${GO:-go}"; "$GO" build ./... && touch built` is refused as `lab-matrix-store-write`, as is the line without its assignment, while `GO=go; "$GO" build ./... && touch built` is allowed. Scripts often let their caller choose a tool this way, and the guard does not take the default as fixing the name. The lines that the remedy wants allowed should include this one.
