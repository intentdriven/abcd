---
schema_version: 1
id: "iss-2612232149094058"
slug: "an-agent-that-hands-a-short-script-to-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/match.go"
remedy: "Read the words after a lone dash as a command, as zsh would, and in the same change drop the hold where the program before the dash is held in a variable or substitution and its last path part is no wrapper the guard knows. Never count a dash in a `case` pattern; this needs the marking of iss-2612232027343666. Still refused, shown before and after: a dash that opens a command or follows a wrapper named on the line, with one row for every wrapper in the guard's table, and a dangerous command behind a dash freed here. Test: the refused lines above and `\"$TAR\" cf - .`, allowed after."
---

An agent that hands a short script to a project's own interpreter by a path that starts with a variable, `"$PWD/.venv/bin/python" - <<'EOF'`, is refused by the shell guard (`abcd guard hook`). The reason speaks of a function definition; the line has none. `namesRedefined` takes the lone dash, which only means standard input, for a zsh word that can change what a name runs. A formatter, `"$BIN" fmt -`, and a later `case` arm `-)` on its own line meet the same refusal. In 311,423 real lines at least 57 were refused this way, most for a second cause too. The path spelled out passes, and so does a script in a file. Seen with `guard check`, none run.
