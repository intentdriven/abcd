---
schema_version: 1
id: "iss-2612252212437409"
slug: "a-refusal-that-names-flagged-files-or"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/unseen.go"
remedy: "Cut each quoted name at a byte bound, keeping its end, which holds the file name, and marking the cut; test with a long name that the way past still reads."
---

A refusal that names flagged files or submodules bounds how many names it gives, not how long each is. quotedPaths in internal/core/ahoy/worktree/unseen.go quotes the first five whole, and a path can run to thousands of bytes, more once escaped, so a prune row or a guard refusal can be swamped by names its worktree's writer chose, and the way past that follows them is pushed out of sight. Read in the code; no such name was tried.
