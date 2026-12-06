---
id: dcn-2612060609553894
slug: cirace-1205-pull-request-2013-leaves
date: 2026-12-06
---
2026-12-06 — cirace-1205 (pull request 2013) leaves tonight's cut and stays open unarmed. Its first merge-group run, on 6 December, ran the loop package first as the change intended, but that package then took 4202 seconds under the race detector and hit its 70-minute test timeout, slower than the 3378 to 3570 seconds it took when named seventh. Reordering does not fit loop inside the job, so the change does not do what its decision of 5 December claimed, and landing it would trade a watchdog stop for a test timeout. The cut proceeds without it. A watchdog stop on a set member is rerun, since no test fails in it. The lasting fix is a race job of its own for the loop package (iss-2612052215194304, escalated to major), made as its own change after the cut. Reverse by re-arming pull request 2013 if a further run shows loop finishing well inside the timeout.
