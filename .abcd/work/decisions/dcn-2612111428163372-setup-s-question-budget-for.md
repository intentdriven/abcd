---
id: dcn-2612111428163372
slug: setup-s-question-budget-for
date: 2026-12-11
on_auto: true
---
2026-12-11 — Setup's question budget for itd-2610240823055889 counts the commit-checks question as its own question, settling the part of dcn-2610241228598485 that dcn-2611201429114791 left open, under facilitator.mode auto while the person is away. Grounds: the question arms the clone's committed hooks (core.hooksPath in .git/config), after which git runs scripts from the repository on every commit, so it is an approval of the same kind as the shell-settings and status-line questions criterion 3 keeps separate, and folding it into the plan screen's single proceed would let one yes arm code execution unseen; the person's 20 Nov ruling already chose to keep each person-approved step its own question rather than fold it. So a fresh account with the suggested answers is asked at most six questions (download, shell settings, plan screen, commit identity, status line, commit checks) plus one for each missing tool, and the commit-checks question is asked only in a clone whose committed hooks exist and are not armed. spc-2610242112593216 is built to that budget. To reverse: fold the commit-checks question into the plan screen as a listed change and lower the budget to five plus tools.
