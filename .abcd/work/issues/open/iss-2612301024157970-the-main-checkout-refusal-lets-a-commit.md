---
schema_version: 1
id: "iss-2612301024157970"
slug: "the-main-checkout-refusal-lets-a-commit"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of the main-checkout refusal (itd-148)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/maincheckout.go"
remedy: "In the main-checkout rule, judge a command after an unchained cd in each folder it can run in, and refuse where every one of them is a main checkout; test the semicolon and the two-line forms, and a cd out to a worktree that stays allowed."
---

The main-checkout refusal lets a commit through where a cd into the main checkout stands before it without an and-chain, on the same line after a semicolon or on a line of its own: the guard does not take the folder as fixed, so it does not judge the git command, also where the shell already stands in that checkout and the folder is certain. Agents write this form every day.
