---
schema_version: 1
id: "iss-2612232027360507"
slug: "an-agent-cannot-activate-an-environment"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/carried.go"
remedy: "In `segmentDefines`, an `alias` or `unalias` whose words are all fixed and hold no `=` and no option (`unalias -a` aside) defines nothing. An alias with a value, a function, an `eval` or a `source` still ends the reading. `stockReading` and what only it uses can then go. Two rows of `TestAnEditedUVCygpathTestIsStillRead` pin today's by-product and change. Test: the older templates before `&& pytest`, refused today, allowed after; an alias with a value stays refused. A relative write after such a source is a separate refusal, which stays."
---

An agent cannot activate an environment made by a virtualenv older than 20.38.0: the guard (`abcd guard hook`) refuses `source .venv/bin/activate && pytest`, though `commands/guard.md` lists only a relative write for such a script. `segmentDefines` takes any `alias` or `unalias` as able to give every name a new meaning, so the script's own `alias pydoc` and `unalias pydoc` line stops the guard reading its `cygpath` lookup as that program. It then reports a program name the line does not fix, with advice nobody can follow. First in v0.18.0, by tags and code read. Seen with five older templates, judged as text. `.venv/bin/python -m pytest` works.
