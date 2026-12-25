---
schema_version: 1
id: "iss-2612240353481486"
slug: "library-ledger-flip-ignores-a-locator-or"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/source.go"
remedy: "Mark `--flip` as exclusive with each of the seven other fields, as it already is with `--list`, so the command exits 2 and writes nothing. Say in the help that a corrected line is appended first and then flipped. Test, failing first: `--flip` with `--locator` on a citable line exits 2 and leaves the ledger byte for byte as it was; `--flip` alone still works."
---

library ledger --flip ignores a locator or path given on the same line and reports success. A person cites line 3 of the source ledger publicly and adds what they now know: `abcd library ledger --flip 3 --locator "pp. 4-6"`. abcd copies line 3 as it was, commits the copy and reports success. The new locator is dropped without a word. The same holds for `--decision`, `--claim`, `--source`, `--influence`, `--used-in` and `--corrects`. The ledger can still be put right: append a corrected line with `--corrects 3`, then flip that line. Read in the code; not run. Since v0.11.1.
