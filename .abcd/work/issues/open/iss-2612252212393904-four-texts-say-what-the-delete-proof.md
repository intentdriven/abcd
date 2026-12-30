---
schema_version: 1
id: "iss-2612252212393904"
slug: "four-texts-say-what-the-delete-proof"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/deletes.go"
remedy: "Name both conditions in the lesson and in the guard allow help, regenerate the command reference, and have the two successors in guard.json ask for pull requests by base as well as by head."
---

Four texts say what the delete proof asks for and leave out what it now also asks: that no open pull request has the branch as its base, and that a worktree holds no work a status leaves out, a submodule's or a flagged file's. They are DeleteLesson in internal/core/guard/deletes.go; the help of guard allow in internal/surface/cli/guard_allow.go, with its generated copy in docs/reference/cli/commands.md; and the two remote-delete successors in internal/core/guard/defaults/guard.json, whose gh pr list command asks by head only, so a person who follows it can delete the base of an open pull request by their own hand.
