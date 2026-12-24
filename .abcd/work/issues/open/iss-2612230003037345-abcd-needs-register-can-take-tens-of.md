---
schema_version: 1
id: "iss-2612230003037345"
slug: "abcd-needs-register-can-take-tens-of"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/needs/register.go"
remedy: "Keep the guards as they are, since dropping the worktrees from the list would weaken the refusal of a tool inside a held lane. In internal/core/tools, remember within one act the worktree list for each shared git directory and the forms of each tree, so the second and later guards of the same repository cost a lookup. Test with a few hundred worktrees and a count of the directory reads."
---

abcd needs register can take tens of seconds before it asks anything in a repository with hundreds of worktrees, because its cost grows with the square of their number. It makes one guard per worktree, and each check of a guard then lists every worktree of the repository again. A test with 323 worktrees took 72 seconds; that layout reads more links than a real one, so a real checkout should be faster. Every other lookup of a tool, such as each one of gh, reads the list once, about 38 ms at that size.

Added 23 December 2026: a smaller cost in the same file. Bare `abcd needs` walks the history twice (`RepositoryKey`), also with no tool list: 0.30 s here against 0.13 s for `abcd mode`. Call it only when the list holds a tool, and take the first `rev-list`'s one line as the root, keeping the shallow, two-root and full-SHA checks. `abcd needs waive` needs one walk too. Read in the code and timed; no test was run.
