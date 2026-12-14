---
schema_version: 1
id: "iss-2612131923300420"
slug: "a-drive-proving-a-changed-hooks-entry"
severity: "minor"
category: "security"
source: "review-followup"
found_during: "drivehook-1213 security review of iss-2612131638030281"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/remoteid.go"
remedy: "record each hooks folder's resolved path with the start's hold, and accept a matched parent directory only where it is the root as written or its link stood when the drive started"
---

A drive proving a changed hooks entry against origin's tip (relUnder in internal/core/implement/loop/remoteid.go, iss-2612131638030281) places a held path outside its trees under the first of its parent directories, from the top, that resolves to the checkout's root, so a folder outside the tree that holds a held hooks folder (a global hooks folder, or the main checkout's git directory hooks for a drive in a linked worktree) and is made a link to the checkout's root maps that hooks entry to the tip's file at the same trailing path (pre-commit, hooks/pre-commit), which the drive then takes in. The hook's role still comes from its own name, the tip file must match it letter for letter, and a hooks folder linked to the root walks the whole checkout, which the hooks entry cap refuses in any real repository.
