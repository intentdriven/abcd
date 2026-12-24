---
schema_version: 1
id: "iss-2612232152004764"
slug: "your-gitignore-has-a-common-line-such-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/uncommitted.go"
remedy: "After writing a record in a repository set to private, ask git which rule ignores its path. If one does, print `ignored: <file>:<line> keeps this record out of git`. Give the same reason in the decisions check of `abcd lint`, in place of the install advice. The refusal for a linked worktree is a record of its own and asks git the same question; build that one first. Test, failing today: with `work/` in `.gitignore`, `capture` names the file and the line; without it, the output is unchanged."
---

Your `.gitignore` has a common line such as `work/`. You file issues and decisions with abcd, and each command says it succeeded. A colleague who clones the repository finds none of them. Git applies that line at every depth, so it also covers `.abcd/work/`, where abcd keeps these records. abcd normally warns that a record is not committed yet, but it takes that from git status, which leaves ignored files out. The one record that can never be committed is therefore the one without a warning. `abcd lint` notices something, but its advice, running `abcd ahoy install`, changes nothing. Seen in a throwaway repository.
