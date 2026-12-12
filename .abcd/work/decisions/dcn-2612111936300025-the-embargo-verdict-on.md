---
id: dcn-2612111936300025
slug: the-embargo-verdict-on
date: 2026-12-11
door: two-way
risk: low
reverse: "A decision naming another verdict for that advisory's private record; the store records a new verdict only while its advisory is open, so reopening it is the person's act on GitHub first."
on_auto: true
---
2026-12-11 — The embargo verdict on the private advisory record (the plugin hook silently letting an older abcd on PATH judge when the plugin's own binary is missing) is public-track, decided by the technical facilitator on auto. Weighed against abcd-fixes-what-it-adds: the problem would not exist without abcd, since the fallback is abcd's own, so it is abcd's to fix, which rules out not-abcds; and it is a real gap, which rules out not-a-vulnerability. It is not held under embargo because the guard is a filter for mistakes and not a boundary (adr-42): anyone able to remove the plugin's binary gains nothing over having no guard but the silence. The fix is the open public issue iss-2612051645196133: print a notice whenever the copy on PATH judges, and say when it is older than the newest release the machine has recorded. The store already records this verdict, set by the person on 5 Dec; the earlier vulnerability verdict of 2 Dec stands only in the record's history, and the record sits in the store's wontfix folder off the held list. A fresh triage through the store's own verb was tried as a dry run and refused, because the advisory is already closed on GitHub and so takes no new verdict; nothing was written, the real triage was not run, and the advisory was not touched. Reverse by a decision naming another verdict, after the person reopens the advisory.
