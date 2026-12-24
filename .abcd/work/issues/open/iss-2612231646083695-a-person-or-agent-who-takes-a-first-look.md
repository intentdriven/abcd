---
schema_version: 1
id: "iss-2612231646083695"
slug: "a-person-or-agent-who-takes-a-first-look"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/banlist_scaffold.go"
remedy: "Change only the words. Where `.gitignore` holds no abcd lines yet, the hint of `banlist.public_family_missing` says that `abcd ahoy install` writes those lines first and then this config, and that git could not be asked if the gap is still there afterwards. Leave the probe, the resolvable mark, `stepBanlist` and the waiting questions as they are. Test, seen failing first: in a fresh repository with no `.gitignore`, the hint names the install and does not ask the reader to make git available; with the lines present and no answer from git, today's hint stays."
---

A person or agent who takes a first look at a repository without abcd's `.gitignore` lines, with `abcd ahoy doctor`, `abcd ahoy --show gaps` or `abcd ahoy --json`, is told that git could not be asked and that no install closes the gap, and can lose turns repairing git. git had answered that nothing is ignored. `CheckIgnored` gives an empty set both for that answer and for a failure, and `checkBanlistIgnores` reads it as no answer. The house-style question is also left out of the waiting questions. Refusing to write on an empty answer stays right (dcn-2607130000000004). `abcd ahoy install` writes the file, except with visibility public. Read in the code; no test was run.
