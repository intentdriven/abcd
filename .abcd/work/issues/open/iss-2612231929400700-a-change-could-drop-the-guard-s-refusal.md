---
schema_version: 1
id: "iss-2612231929400700"
slug: "a-change-could-drop-the-guard-s-refusal"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_occupancy.go"
remedy: "Add a hook test beside `hook_needs_store_test.go` with its own written list of one path for each of the six stores: each file tool's write must be denied, naming the store. The list must not come from a table the hook ranges over, or a row dropped there would drop its test too. Keep the order and words of the refusals, which the sibling tests assert. Name the ledger in `storeWriteRefusal`'s comment. Watch the test fail with the ledger's condition never true."
---

A change could drop the guard's refusal of a file tool's write into the spend ledger (`abcd guard hook`) with every guard hook test still passing. `storeWriteRefusal` makes that refusal for six stores. Five have a hook test; the ledger has only a test of its path rule, which never asks whether the hook calls it. The refusal works today. The finder made the ledger's condition never true, and every guard hook test of the command-line package passed. The function's comment also names only the other five stores. This is in no release, and no launch reads the ledger yet, so nothing is harmed today.
