---
schema_version: 1
id: "iss-2612252212369314"
slug: "a-repository-made-inside-a-tracked"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/unseen.go"
remedy: "Write the test first; then, from the index listing already read, look for a .git folder in each folder that holds a tracked file, hold the worktree where one stands, and make the same look in the recursive delete proof for folders at and below its target."
---

A repository made inside a tracked folder of a worktree goes with the worktree, and nothing lists what it holds. Seen in a throwaway repository with git 2.52.0: a/f was committed, a worktree added, git init run in the worktree's a/, f committed there and a change stashed; the worktree's status with ignored and untracked files then listed nothing, and its index lists a/f as an ordinary file. So the commits and the stash in a/.git are unseen by the status and by the check for work no status lists, which looks for flagged files, submodule working trees and a modules folder. No removal was seen to finish. Read in the code and not run: the delete proof of a recursive removal of a folder above the inner repository lists a/f, reads a status that shows nothing, and would pass it. git's own removal of a worktree reads the same status, so this is older than that check.
