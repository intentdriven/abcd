---
schema_version: 1
id: "iss-2612301350545566"
slug: "function-holding-a-commit-refused-before"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "review of the main-checkout rule, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "maincheckout.go, mainCheckoutSignal near line 132, in internal/core/guard"
remedy: "Judge the body of a function where the line calls it, in the folder of the call, with a test of a definition followed by cd into a worktree and the call, and one of a call made in the main checkout that stays refused."
---

The main-checkout rule refuses a line that only defines a function holding git commit and calls it after a cd into a linked worktree. The commit would land in the worktree, so the refusal is needless and an agent has to rewrite the line.

The rule comes with the itd-148 change.
