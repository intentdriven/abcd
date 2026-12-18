---
id: dcn-2612170903281180
slug: abcd-s-sandbox-fence-covers-only-the
date: 2026-12-17
on_auto: true
---
2026-12-17 — abcd's sandbox fence covers only the agents abcd itself launches (a build's, a drain's and a drive's roles, the drain's judge, the interviews); a sub-agent a host session dispatches is covered by the host's own shell sandbox with its per-command way out closed, which the fence spec (spc-2610161751056096) and itd-2610161710316538 are to name as that cover; abcd ahoy does not yet report that sandbox off, and iss-2612171000353412 owes that report. Grounds: the 17 Dec home-folder delete on the second account came from a host-dispatched reviewer that ran commands outside both the guard's sight and the fence's scope (the fence-scope issue the second account filed that day, on a records branch not yet landed); abcd cannot wrap a process it does not start, and turning the host sandbox on is the person's own settings change. Every agent brief abcd's sessions write is to carry two rules meanwhile, a convention nothing yet enforces: no test line run in a real shell outside a write-denying sandbox, and no script that hands such lines to a shell. Reverse if the host gains a hook through which abcd can wrap the sub-agents it dispatches.
