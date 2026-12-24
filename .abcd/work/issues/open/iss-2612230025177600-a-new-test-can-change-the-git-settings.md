---
schema_version: 1
id: "iss-2612230025177600"
slug: "a-new-test-can-change-the-git-settings"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/question_budget_test.go"
remedy: "In ahoy/question_budget_test.go, make the call through the repository that gittest.NewRepo returns. Then have gittest's TestTestGitCallsAreHermetic refuse a git command in a test whose environment is never set in the same function, with a list of today's places that can only get shorter, as TestNoNewWallClockBound has for time limits."
---

A new test can change the git settings of a real repository. It sets core.hooksPath with a git command that takes over the caller's environment, so if the tests start with GIT_DIR or GIT_COMMON_DIR set, as in git rebase --exec or a hook in a linked worktree, git writes to that repository and not to the test's own. In abcd's checkout the value is already the same, so nothing changes; elsewhere it would switch the repository's own hooks off. The check that is meant to prevent this looks only at whether a test file imports the helper package, not at whether each git call uses it.
