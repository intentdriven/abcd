---
id: dcn-2611300318284109
slug: a-pull-request-the-stop-check-finds
date: 2026-11-30
---
2026-11-30 — A pull request the stop check finds stacked by its commits is owed no item at all, not an OwedStacked item: only its arming waits, named in a note as waiting on its base, while failing checks and a conflict stay owed as before, and the test applies only where land's own does, a merge queue guarding the default branch and the pull request unarmed. Grounds: iss-2611262226253325; land defers the arming only where a merge queue gates the default branch; an OwedStacked item would owe a merge from the base that the queue makes pointless; a stacked branch with no pull request already reads as waiting on its base through a note. Reverse: if a stacked pull request needing a review or verification should hold stops, route it through the clearing rule (stacked) with the base named.
