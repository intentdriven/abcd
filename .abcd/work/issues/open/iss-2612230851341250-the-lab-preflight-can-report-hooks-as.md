---
schema_version: 1
id: "iss-2612230851341250"
slug: "the-lab-preflight-can-report-hooks-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lab/preflight.go"
remedy: "In checkHooks, also list hook.*.command with --show-scope under the same environment. Refuse an enabled hook from global or system configuration, leave one that the snapshot's own configuration defines, and honour hook.<name>.enabled=false. Test: a global configuration declaring such a hook makes the hooks check fail, and passes once the snapshot disables it."
---

The lab preflight can report hooks as isolated although a hook from the person's own git configuration would run inside the lab. checkHooks in internal/core/lab/preflight.go asks git only for core.hooksPath and, finding it unset, says the snapshot runs its own hooks folder. Later git releases, from 2.54, also run hooks declared in configuration as hook.<name>.command with hook.<name>.event, which this check does not ask about. It needs such a git and a person who declares hooks that way. A system git of version 2.54 is already in use, so a session that finds it first on PATH reaches this. It was read, not tried; abcd's research note on hooks records that git 2.54 runs such hooks from any configuration scope.
