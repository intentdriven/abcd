---
id: dcn-2611300318287624
slug: the-stop-check-s-stacked-test-fetches
date: 2026-11-30
---
2026-11-30 — The stop check's stacked test fetches nothing and keeps today's behaviour where it cannot read: a base head this checkout does not hold, a share git cannot read, a missing default branch or an unread armed listing leave a behind, unarmed pull request owed its arming as before, with a note saying what was not read; a share read the check's deadline ended owes nothing on that account and marks the reading cut short, as the queue's other reads do. Grounds: iss-2611262226253325; the stop check's time budgets (ForgeDeadline, RulesetDeadline) and its disk-only reads beyond the listing; inventing a waiting state from an unread share would hide work the session may owe. Reverse: if unheld base heads prove common, fetch the base's refs/pull head under RulesetDeadline before judging.
