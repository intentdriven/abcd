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
remedy: "Give every test in internal/surface/cli/statusline_test.go that runs git without widened budgets either widenBudgets(t) (statusline_deadline_test.go, the helper iss-2611030857252735's fix used), raising its 2s previousCommandBudget again where the test runs a previous command, or a statuslineGitContext with no git deadline (context.WithCancel on the parent) and a raised statuslineBudget, with previousCommandBudget left at 5s"
---

TestStatuslineUnmanagedRunsThePreviousCommand races real git against the status line's 300ms git budget and failed on a loaded CI runner. On 2026-12-23 the merge-queue run of a records-only pull request failed it in the race-enabled internal tests on Linux (GitHub Actions run 51251442204, job ubuntu suite, shard 2 of 3): it wanted the previous command's exit 3, stdout and stderr, and got exit 0, empty stdout and the stderr note "git did not name the checkout within 300ms, so the status line is empty for this refresh". The 300ms clock starts before the verb reads the payload and loads the settings, so it covers both as well as git. statusline.CheckoutRoot returns that error only when this context has ended, so the clock ran out before git had named the checkout, the verb took the blank path and the previous command never ran. The test neither widens the budgets nor replaces the statuslineGitContext seam.

Ten of the twelve tests in the file run git at the production budgets: all but TestStatuslineManagedRendersTheRowBadgeFirst and TestStatuslineEmptyStdinStillRendersTheBadge. Nine of the ten assert on output that the blank path changes: this test, TestStatuslineDisabledBehavesAsUnmanaged, TestStatuslineWithNoPreviousCommandPrintsNothing, TestStatuslineBadPayloadStillRendersTheBadge, TestStatuslineOverCapPayloadIsNamed, TestStatuslineResolvesTheCheckoutFromThePayload, TestStatuslineSettingsNotesGoToStderr, TestStatuslineFallbackMarkerRefusesToRecurse and TestStatuslineFallbackCarriesTheMarkerToTheChild. The tenth, TestModeAndStatuslineTouchNoNetwork, checks only the count of network requests.

The closest prior record is iss-2611030857252735 (resolved): the same 300ms budget failure with the same note, in TestStatuslineWritesOnlyTheFillFile on a merge-queue race run, fixed with widenBudgets. Also related: iss-2610230814127624 resolved two deadline tests that raced a 2s git budget and added the seam.
