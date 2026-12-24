---
schema_version: 1
id: "iss-2612240314473933"
slug: "a-clock-set-far-ahead-drops-settled"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "the fix round on step 1 of spc-2612232334382302"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/spendlimit/book.go"
remedy: "Keep settled entries for longer than any clock slip worth guarding against, or move the lines a write drops to a side file the person can read, with a test."
---

The spending ledger drops settled entries by the age the clock gives them (ledgerFile.write in internal/core/spendlimit/book.go), so a clock set wrong can cost it entries that still count, for good. A clock set wrong is within the residual itd-2612232132490271 lists, and nothing calls the ledger yet. The second step of spc-2612232334382302 gives the ledger its first caller, so this is to be settled before that step or with it.
