---
id: dcn-2612240534155318
slug: the-issue-resolution-check-keeps-one
date: 2026-12-24
door: two-way
risk: low
reverse: "In ids_entering_closed, count an open merge base only where the commit that closed the record is its ancestor, and add the case."
on_auto: true
---
2026-12-24 — The issue-resolution check keeps one known imprecision. A branch with several merge bases, of which one is older than the closing of an issue and still holds it open, can count that closing as its own although none of its commits makes it, when the default branch has reopened the issue since. The author then gets a green check on the branch and the refusal only once the pull request or the merge queue checks the merged result, where there is one merge base. No record is lost, the refusal names the right cause, and three rare things have to come together. Finding the commit that closed the record at each merge base would cost further git calls and further ways to fail in a check that every push passes. The comment in ids_entering_closed names the case.
