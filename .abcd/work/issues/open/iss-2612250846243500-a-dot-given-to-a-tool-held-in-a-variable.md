---
schema_version: 1
id: "iss-2612250846243500"
slug: "a-dot-given-to-a-tool-held-in-a-variable"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "reading of the guard repairs of 24 and 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/carried.go"
remedy: "Stop counting a `.` operand as a command where the text settles which program the variable names, unless that program is a shell or hands what follows to the current shell to run. Not one word of the second kind, in any shell the guard reads, may fall under the exception. `command`, `builtin`, `eval` and `exec` belong to it, as do `noglob`, `nocorrect` and `-` of zsh; the builder reads each shell's manual for the whole set and does not rely on this sentence. A `.` that really is the command stays refused: `. a.sh`, `command . a.sh`, `builtin . a.sh`, those words arriving through a variable, and a `.` after a name that can expand to nothing. Test: allow the line above, refused today, and its variants with `\"${JQ:-jq}\"` and in a script; keep a refusal, for a file the same text wrote, for each word of the set and each other form just listed."
---

When the program is named by a variable, the guard takes a bare `.` argument for the `.` that sources a file. `abcd guard hook` answers `JQ=jq; echo '{}' > a.json; "$JQ" . a.json` with `script-written-then-run`, yet permits `echo '{}' > a.json; jq . a.json`. The reason it gives does not hold: `.` is the filter `jq` receives, and `a.json` is never executed. Writing `"${JQ:-jq}"`, swapping `jq` for `find`, or putting the line in a script changes nothing, and neither does the choice of program. A filter such as `.name` passes. Judged as text on 25 December 2026 with a source build holding the default branch as it stood that morning; nothing was run. iss-2612232149033440 also concerns a program held in a variable; test the two apart.
