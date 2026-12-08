---
id: dcn-2612070904215756
slug: the-ci-limits-warning
date: 2026-12-07
door: two-way
reverse: "Change the defaults in the one place the envelope reader declares them, or replace the fit with a percentile of recent runs if the line proves noisy."
on_auto: true
---
2026-12-07 — The CI limits warning (iss-2612060929398072) measures each test job against the first limit it would meet, the job clock's watchdog (the job's cap less the workflow's margin), not the merge queue's response cap behind it; it fits a straight line through the passed runs of the last 28 days and warns when the line reaches that limit within 14 days, or when the slowest passed run already stands above nine tenths of it. The horizon, the window and the fraction are defaults the envelope file may restate. Grounds: the watchdog, at 80 minutes then, stood ahead of the job cap and the queue cap among the limits that stopped three pull requests in the two days before 6 December, the loop package grew by about 270 seconds a week for five weeks so a two-week horizon gives roughly one release cycle of notice, and a straight line is the simplest reading a person can check by eye against the runs it names.
