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
---

The long help of abcd implement load says the waiter prints one line when it starts waiting, one when it first finds the machine free, and nothing more until it opens; it prints a waiting line on each change of the conditions holding the gate shut, after a settle line whose re-check finds it shut, every ten minutes while it stays shut, when a holder goes quiet, and at each back-off. The same sentence stands in commands/implement.md and in the generated CLI reference.
