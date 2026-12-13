---
schema_version: 1
id: "iss-2612131059099936"
slug: "the-plain-shell-test-that-lets-the-lab"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Widen plainStringShell to read these shapes as plain: option words that take a value but run no file (-o NAME), --noprofile and --norc, assignment prefixes outside startupNames, operands after the string, the keywords and group openers before the shell, an unset of a startup name before it, and a startup name set only by a command after the shell. A word between the shell and -c (bash NAME=v -c) stays refused, because bash runs that word as a script file. Give each widened shape a must-refuse twin, and keep the startup-file, interactive or login and wrapper refusals as they are."
---

The plain-shell test that lets the lab store's rule leave a source inside bash -c or zsh -c alone still refuses everyday shapes, as main does: options such as bash -euo pipefail -c or -o pipefail, a non-startup assignment prefix such as PYTHONPATH=., operands after the string (bash -c '…' _ arg), --noprofile --norc, a shell after time, if … then, a brace group or !, a line that runs unset BASH_ENV first, and a startup name set only after the shell has run (bash -c '…'; export BASH_ENV=x), which cannot reach a shell that already ended. A false refusal of such everyday work fails the person as much as a missed hazard does.
