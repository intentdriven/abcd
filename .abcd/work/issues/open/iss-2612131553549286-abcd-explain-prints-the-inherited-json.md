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
remedy: "In abcd explain, print the inherited --json flag as one short line that says it emits machine-readable JSON on stdout, dropping the inherited-from note and the refusal-shape account, which stays in the JSON contract documentation and in abcd explain of a refusal code."
---

abcd explain prints the inherited --json flag at full length on every command: after the flag it adds that it is inherited from abcd, then a long account of how a refusal is shaped as a JSON object, with its code, hint and next members and its exit status. On a page explaining one command this buries the command's own flags under a paragraph the person did not ask for.
