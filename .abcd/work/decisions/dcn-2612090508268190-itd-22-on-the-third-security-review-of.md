---
id: dcn-2612090508268190
slug: itd-22-on-the-third-security-review-of
date: 2026-12-09
door: two-way
risk: low
reverse: "a decision letting a host's shim read a host-set ABCD_HOST"
on_auto: true
---
2026-12-09 — itd-22, on the third security review of the plan, every shim sets ABCD_HOST itself and hook-corpus proves it under a hostile inherited value. Every generated shim, like the reference host's, sets ABCD_HOST to its own host's registered name on each binary invocation, the dogfood rung's included, and never defers to a value the environment carries, as a default-if-unset expansion or wiring that lays the process environment over its own value would. The required hook-corpus check runs the corpus twice more with ABCD_HOST set in the environment the shim inherits before it runs, once to another declared host's name (the fixture host's for the reference host, the reference host's for the fixture) and once to a name no host declares, and every case must give the same answer as the run with the variable cleared; a shim that passes the inherited value through fails the check, naming the host. The reference host is registered, so these runs are the behavioural proof for its own shims too, beside the reading of their text. Grounds: the review found that clearing the variable catches a shim that leaves it out but cannot tell a shim that overrides the environment from one that defers to it, and a deferring shim decodes with another host's profile once a second host is declared, where a tool the guard cannot place runs unguarded with exit 1. Reverse: a host whose harness itself sets ABCD_HOST for its hooks, and a decision letting that host's shim read it. (Amended 2026-12-09, on the fourth security review: the cleared run and both hostile runs are made once for every rung a shim has, the plugin's binary, an accepted PATH binary and a dogfood build, and a shim that defers on any rung fails, naming the host and the rung; dcn-2612090543288024.)
