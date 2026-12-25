---
schema_version: 1
id: "iss-2612230012403438"
slug: "the-guard-misses-a-string-behind-grouped"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "In heldShellUnread (guard/hostheld.go), find the string by the rules the main reader already has (shellClusterReads in payload.go) instead of a second list of options: it is the first word after the -c group that is no option, past the values of -o, -O, --rcfile and --init-file. Reading the code suggests the same loop also misses -oe pipefail -c, --rcfile f -c, -euoc pipefail, -c -x and -c --. Add a row for each to TestHostHeldShapes, seen to fail first, and one for -euo pipefail -c with plain text, which stays allowed."
---

In a session nobody attends, the guard misses a shell string that the host may stop to ask about when a group of options stands before it, as in bash -euo pipefail -c with a substitution in the string. The page says such a string is refused (commands/guard.md), because the host's question would wait with nobody to answer. The reader steps over an option's value only when the option stands alone (-o, -O), so after -euo it takes pipefail for the script's name and stops looking. No delete gets through: the rest of the guard still blocks one with a variable path behind this spelling. None of the 197,777 recorded shell calls on this account used it, so the cost so far is nothing; if the host does ask, an agent can wait for hours, as one did on 1 December 2026.

Added 24 December 2026: the same reading keeps its own wrapper list (`heldWrappers`), shorter than the one in `match.go`. It does not step `time -p`, `stdbuf -o L`, `xargs -J %` or `sudo --user name`, and misses the shell string behind them. Use the list in `match.go`, and step the options of `time`. A held row for each, seen failing first. Such lines are rare.
