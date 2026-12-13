---
schema_version: 1
id: "iss-2612112208516378"
slug: "the-lab-store-s-own-files-are-kept-from"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "Sandbox the process that writes the lab store (or make the store writable only through abcd lab), so the store no longer rests on the guard's reading of the line, then narrow the sourced-file reader to the mistakes it filters"
---

The lab store's own files are kept from a mistaken write only by the shell guard reading each command line, and a line that runs a script or gives an interpreter a program reaches the store unread; the sourced-file reader in internal/core/guard/sourced.go grows with each shell form a reviewer finds, which the decision on the rule's bound stops inside its own change
