---
id: dcn-2612241303149948
slug: a-fix-that-began-with-an-outsider-s
date: 2026-12-24
door: two-way
risk: high
reverse: "Record a new decision naming the other rule and change the last criterion of itd-2612241302336614; nothing is built on it."
on_auto: true
---
2026-12-24 — A fix that began with an outsider's public issue does not land unattended, with the technical facilitator on auto too: it passes the ordinary gates, then waits for a person's approval of the branch, recorded with abcd land --approve, and holds no other work while it waits. Grounds: the fix lane receives a failing test and never the report itself, but the test is written by a model that read the report, so a person looks at the result. The looser rule weighed first let such a fix land unread when it touched nothing on the project's publish-surface list. That list was made for another purpose, naming what is published, so it cannot carry that promise. A fix for a private report is outside this rule: it stays on a local branch and lands just before the release, as itd-2610112239022766 records. The two reviewers of dcn-2612241300113242 disagreed on this. It binds the draft itd-2612241302336614, which is not built and cannot be planned until adr-2612241302351648 is amended, so nothing lands this way yet. The product thinker may choose a looser rule instead.
