---
schema_version: 1
id: "iss-2612230118559051"
slug: "on-a-computer-whose-owner-has-chosen-to"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/dogfood/dogfood.go"
remedy: "In internal/core/dogfood/dogfood.go, take the main checkout to look at from the worktree's own .git file, and keep the one listing made from that checkout, which is the proof that the worktree belongs to it. That saves one listing and needs no new proof. Do not replace the second listing with the .git file alone: a copied file would then pass. Test by counting the git processes of Resolve in a linked worktree."
---

On a computer whose owner has chosen to run abcd's hooks from a fresh build, every hook first starts a second abcd to find that build, and in a linked worktree this lists all the repository's worktrees twice. With 332 worktrees one listing takes 0.04 seconds, and the whole step about 0.14, added up from its timed parts. It is paid at every shell command and file change an agent makes, every prompt and the end of every turn: about 40 seconds in all over 300 such calls, and more processes on a loaded machine. Only abcd's own developers can choose this.
