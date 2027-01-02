---
schema_version: 1
id: "iss-2701020301467334"
slug: "a-line-in-a-gitignore-that-opens-with"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of the setup repairs"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Leave a pattern that opens with two slashes as written when two spellings of a rule are compared"
resolution: "A pattern opening with two slashes is no longer folded into the one-slash spelling, so setup writes its own line beside such a line and asks before taking one out"
impact: fix
---

A line in a .gitignore that opens with two slashes is taken for the line with one. git matches nothing with it, yet abcd reads a hand-written //.abcd/ or //memory/ outside its block as already keeping that folder out. Public setup then leaves its own line out of the block, or takes it out without asking, and the report names nothing, so the folder is no longer ignored. Found by reading the comparison in the gitignore code.
