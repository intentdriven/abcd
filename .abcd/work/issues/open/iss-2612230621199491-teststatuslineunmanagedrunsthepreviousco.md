---
schema_version: 1
id: "iss-2612230621199491"
slug: "teststatuslineunmanagedrunsthepreviousco"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "merge-queue CI run of a records-only pull request, 2026-12-23"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/statusline_test.go"
remedy: "In the test, replace the statuslineGitContext seam with one that sets no git deadline (context.WithCancel on the parent) and raise statuslineBudget alone, leaving previousCommandBudget at 5s, so neither git question on the unmanaged path races a short clock"
---

TestStatuslineUnmanagedRunsThePreviousCommand races real git against the status line's 300ms git budget and failed on a loaded CI runner. On 2026-12-23 the merge-queue run of a records-only pull request failed it in the race-enabled internal tests on Linux (GitHub Actions run 51251442204, job ubuntu suite, shard 2 of 3): it wanted the previous command's exit 3, stdout and stderr, and got exit 0, empty stdout and the stderr note "git did not name the checkout within 300ms, so the status line is empty for this refresh". statusline.CheckoutRoot returns that error only when its context has ended, so git overran its share, the verb took the blank path and the previous command never ran. The test neither widens the budgets nor replaces the statuslineGitContext seam; other tests in the same file that run git under the production budgets are exposed the same way. Related prior art, not the same tests: iss-2610230814127624 resolved two deadline tests that raced a 2s git budget and added the seam.
