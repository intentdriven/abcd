---
schema_version: 1
id: "iss-2612232027343666"
slug: "an-agent-is-refused-ordinary-shell-that"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "Read a case arm as a list of patterns, not as a pipe: mark an arm that opens with `(` as `casePattern` too, and have `readsScriptStream` pass over such words. Do not read `$+name[...]` inside `(( … ))` as a function's definition. A real stream into a shell inside an arm must stay refused. Test: the arm with and without its opening parenthesis, typed, sourced and run, and the zsh test, refused today and allowed after; a real stream inside an arm stays refused."
---

An agent is refused ordinary shell that does nothing dangerous (`abcd guard hook`). A `case` arm that lists shell names, such as `dash|sh|ksh)`, is taken for a pipe into a shell, whether typed on a line, sourced or run: `readsScriptStream` never asks whether a command is a case pattern, and an arm that opens with `(` is not marked as one. Zsh's test for a function inside `(( … ))`, `$+functions[name]`, is refused as a form the guard cannot read. The start scripts of rvm and sdkman hold one each. Seen with `guard check`, none run; how often agents meet this was not measured. A neighbour is iss-2610261852072295, a `[[ … && … ]]` test cut at the `&&`.

Added 23 December 2026: after an `export` whose names the line does not fix, a catch-all `case` arm `*)` on its own line is read as a command too, so a project script that loads its `.env` file and has such an arm for its usage text is refused for that alone. An arm `-)` on a line of its own is refused as a function. Repair for `*)`: `commandNamed` must not read a `case` pattern as a file pattern (one condition; see also the record on `./configure`); a hazard written in an arm stays refused, tested before and after. Sibling: iss-2610170937296561.
