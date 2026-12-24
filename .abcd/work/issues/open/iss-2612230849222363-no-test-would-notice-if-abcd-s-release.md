---
schema_version: 1
id: "iss-2612230849222363"
slug: "no-test-would-notice-if-abcd-s-release"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/newsactions_test.go"
remedy: "Make the root commit read inside newsActionsApply a variable a test can replace, with gitutil.RootCommitAsStored as its value. Require true for abcdrepo.RootCommit, false for another sha and false on a read error; this needs no git history in the copy under test. Test: making newsActionsApply always return false fails the first case."
---

No test would notice if abcd's release cut stopped refusing its own breaking changes that have no update-news action. The gate works today. checkNewsActions in internal/core/release/digest.go applies only where newsActionsApply says the checkout is abcd's own repository. The test of the refusal replaces newsActionsApply with a stand-in that answers yes, and the only test that calls the real function expects no, for another repository. A change that made it always answer no would pass both. Where an action was missing, TestEveryBreakingChangeInTheDigestHasAnAction (internal/core/afterupdate) would still stop the release in preflight, but only after the cut had written the digest: a late refusal, not a missed one. This was found by reading; no such change has been made. Related record: iss-2612130843481342.
