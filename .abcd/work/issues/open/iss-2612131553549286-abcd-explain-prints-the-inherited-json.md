---
schema_version: 1
id: "iss-2612131553549286"
slug: "abcd-explain-prints-the-inherited-json"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "abcd explain reading, 13 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/explain.go"
remedy: "In abcd explain, print the inherited --json flag as one short line, the first clause of its help (it emits machine-readable JSON on stdout), with no inherited-from note and no refusal-shape account, and change explain's own long help (internal/surface/cli/explain.go, which says each flag's line carries its whole help) to name this exception. The flag's whole help stays where it is (internal/surface/cli/cli.go, the --json usage, about lines 496-497), so abcd explain abcd and the generated reference page still carry it; test: abcd explain of a sub-command prints the inherited --json line within one line, and abcd explain abcd still prints its whole help."
---

abcd explain prints the inherited --json flag at full length on every command: after the flag it adds that it is inherited from abcd, then a long account of how a refusal is shaped as a JSON object, with its code, hint and next members and its exit status. On a page explaining one command this buries the command's own flags under a paragraph the person did not ask for.

This is an exception to the rule of 8 Dec (iss-2612081045144420) that made abcd explain carry each flag's whole help, because a verb's --help now prints only the first clause of each. The exception is narrow: --json is inherited from the root and its help is the same on every command, so it says nothing about the command being explained, and its whole text is one abcd explain abcd away and on the generated reference page. A flag a command declares itself keeps its whole help.
