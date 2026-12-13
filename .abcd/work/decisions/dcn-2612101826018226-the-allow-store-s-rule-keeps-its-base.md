---
id: dcn-2612101826018226
slug: the-allow-store-s-rule-keeps-its-base
date: 2026-12-10
door: two-way
risk: low
reverse: "Scope a pending cd to the group or substitution it was made in, in shellState.at, place the command an env -C runs in its directory, and hold the allow store's lines with tests in allowonce_test.go."
files: ["internal/core/guard/script.go", "internal/core/guard/allowonce.go"]
on_auto: true
---
2026-12-10 — The allow store's rule keeps its base reading of a change of directory made in a shell of its own: a cd inside a ( ) group or a $( ) substitution that has closed, or after a pipe, still places a command chained after the group with && in the directory that cd named, so a copy into the one-shot allow store after such a group is judged in that directory, not in the one the shell is in. It keeps its base reading of `env -C <dir>` (and `env --chdir`) the same way: the command env runs is placed in the directory the line was in, not in the one env runs it in, so a relative copy into the allow store through it is judged there. The lab store's rule reads either line as open, and the stop and the settings rule read the line unplaced. Closing it means the walk every rule shares scopes a pending cd to the group it was made in (shellState.at), and the segments carry no record of which group they are in, so it changes the walk every rule reads, not only the allow store's; it is deferred to its own change behind the allow store's tests.
