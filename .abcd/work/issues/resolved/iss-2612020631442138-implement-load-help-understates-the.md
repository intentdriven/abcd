---
schema_version: 1
id: "iss-2612020631442138"
slug: "implement-load-help-understates-the"
severity: "minor"
category: "documentation"
source: "drift-detection"
found_during: "v0.18.0 release docs-currency review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Rewrite the waiting-line sentence of the implement load long help in internal/surface/cli/implement_load.go, and its copy on the implement command page, to name each line the waiter prints, then regenerate the CLI reference."
resolution: "implement load's long help and the implement page now say that, without --json, the waiter prints a waiting line when it starts waiting, at each look whose conditions holding the gate shut differ from its last line's, at the first look to find the gate shut after a settle line, when the holder of the command hold goes quiet, and every ten minutes while those conditions stay the same; a settle line when it first finds the machine free and at each free look after a waiting line; and a back-off line at each back-off; the CLI reference is regenerated"
impact: fix
---

The long help of abcd implement load says the waiter prints one line when it starts waiting, one when it first finds the machine free, and nothing more until it opens; it prints a waiting line on each change of the conditions holding the gate shut, after a settle line whose re-check finds it shut, every ten minutes while it stays shut, when a holder goes quiet, and at each back-off. The same sentence stands in commands/implement.md and in the generated CLI reference.
