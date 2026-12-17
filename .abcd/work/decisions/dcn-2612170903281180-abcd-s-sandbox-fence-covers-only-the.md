---
id: dcn-2612170903281180
slug: abcd-s-sandbox-fence-covers-only-the
date: 2026-12-17
on_auto: true
---
2026-12-17 — abcd's sandbox fence covers only the agents abcd itself launches (a build's, a drain's and a drive's roles, the drain's judge, the interviews); a sub-agent a host session dispatches is covered by the host's own shell sandbox with its per-command way out closed, which the fence spec and itd-2610161710316538 name as that cover, and which abcd ahoy reports as a gap, naming the setting, when it is off. Grounds: the 17 Dec home-folder delete on the second account came from a host-dispatched reviewer that fed a file of lines to a real shell, outside both the guard's sight and the fence's scope (the fence-scope issue the second account filed that day, on a records branch not yet landed); abcd cannot wrap a process it does not start, and turning the host sandbox on is the person's own settings change, queued for them. Every agent brief abcd's sessions write carries two rules meanwhile: no test line in a real shell outside a write-denying sandbox, and no driver that feeds a file of lines to a shell. Reverse if the host gains a hook through which abcd can wrap the sub-agents it dispatches.
