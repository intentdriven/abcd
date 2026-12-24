---
schema_version: 1
id: "iss-2612230010283379"
slug: "in-abcd-s-own-checkout-an-agent-cannot"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/personacts.go"
remedy: "In adjacentFrom and startsWith (guard/personacts.go), let the line through when the first word that is not an option is explain or help, since no build of abcd routes those words to the act itself. This holds only where the line fixes every word before explain or help, and where the word after an option is read as the option's value, as adjacentFrom already reads it. Add two rows that stay refused: scripts/abcd.sh --view explain needs add, and a line with a variable before explain. Keep needs add --help refused, as dcn-2612161819107504 rules. Add a row for every such command under each spelling the experiment test already lists (personacts_test.go)."
---

In abcd's own checkout an agent cannot look up the help of a command that only a person may run. abcd explain needs add is allowed, but scripts/abcd.sh explain needs add is refused as if it ran the command, and so are help needs add, a built binary and go run ./cmd/abcd. The same holds for experiment resume, implement stop, facilitator auto and ahoy shared-folder. The conventions require scripts/abcd.sh there, so a reviewer who checks the pages against the binary has no allowed form; five sessions met it in December 2026. The plugin's own path is refused as well, for the cause iss-2612161552494309 records.

## Figures 2026-12-23, fourth round

Seen again on 23 December: an agent was refused `abcd experiment --help`, although help writes nothing.
