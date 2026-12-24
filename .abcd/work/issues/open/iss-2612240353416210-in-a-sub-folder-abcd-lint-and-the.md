---
schema_version: 1
id: "iss-2612240353416210"
slug: "in-a-sub-folder-abcd-lint-and-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lint.go"
remedy: "Use one helper in `lint`, `lint docs`, `docs cite`, `lint identity`, `identity render` and `identity init`: without `--root`, and where the current folder holds no `.abcd` of its own, take the top git names and say so on standard error. Leave `--root`, a folder with its own `.abcd` and a folder without git as they are. Correct the help. Tests, failing first: from a sub-folder each command answers as at the top, and `identity init` writes nothing below it. Tests that stay green: the three cases left alone."
---

In a sub-folder, abcd lint and the identity commands judge that folder as if it were the repository. In a sub-folder of a repository that abcd manages, `abcd lint` reports `no AGENTS.md conventions router file at the repo root`, although the file is there, and checks only the files below you without saying so. `abcd lint docs` and `abcd docs cite` do not find their configuration. `abcd lint identity` and `abcd identity render` say that the repository records no identity block and advise `abcd identity init`. Followed with a title and a tagline, that writes a second identity block and its pointer into the sub-folder. The cause: these commands take the current folder for the repository, while `capture`, `decide`, `intent` and the bare `abcd identity` ask git for the top. The help of the lint commands does name the current folder as the default. Nothing is lost; git status shows both files. The answers were seen; the write was read in the code.

Added 24 December 2026: Build with iss-2612231537189535: a `.abcd` folder that is empty or holds only records counts as none, as it then does for the guard. One that holds one of its settings files, or the lint's own `docs-lint.json` or `record-lint.json`, stays its own. Those two names count for the lint alone; leave the five names of that record as they are.
