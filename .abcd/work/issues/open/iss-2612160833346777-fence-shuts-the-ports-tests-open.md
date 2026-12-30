---
schema_version: 1
id: "iss-2612160833346777"
slug: "fence-shuts-the-ports-tests-open"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "Waits on step 7 of spc-2610161751056096: the port rules are built as part of that step, not as a fix of their own; no decision is owed. The product thinker's ruling of 2026-12-26: a test inside the fence opens ports on this computer and talks over them, a server that was up before the fence stays closed to it, and two costs are accepted, that a later server is within reach and that a nearby machine may get to a test's port. The third, that a test listening on a port off abcd's list gets what the person sends there, was accepted on 2026-12-27 (dcn-2612271250550300). Added by the technical facilitator on auto: every fenced run of tests comes under the rule, the srt adapter builds it, running servers are listed as the last step before the fence is raised, only the launch's own proxy is left open, and no launch listens on a port in use or on abcd's list of common service ports. Resolve once abcd's own tests that open a port pass inside the fence."
---

Under the fence's planned network policy a test that opens a port on this computer is refused, so a fenced lane or a drive's fenced preflight cannot run abcd's own tests on macOS: of three packages tried with srt 0.0.83, two ended in a panic at the first such test and 310 of 436 tests never ran. With srt's allowLocalBinding on, the ports opened.

That setting does more than open a port, seen with it on under srt 0.0.79 and 0.0.83 (lab-261216075545-ba88380, P21). The launch reaches every server on this computer. A fenced program that listened on every interface was reached from outside the fence through the computer's own network address, so another computer on the network can be expected to reach it where the firewall lets it; that last part was not tried. And a plain forwarder on the computer carried the launch to a host that is not on the list, while the same host asked for straight was refused. With the setting off, 0.0.83 refused all three; under 0.0.79 only the servers were tried that way, and were refused.

So turning it on is not a detail to write down. With it on, the product thinker's answer to question (c), which addresses a fenced agent may reach, changes, and question (g), that a drive's full check runs inside the fence, can still hold. With it off, (c) holds and (g) cannot be met for abcd on a Mac. Nothing is settled and nothing is built yet.

## Ruled, 2026-12-26

The product thinker answered (dcn-2612261317439293): fenced tests get this computer's ports, whatever was already serving is shut to them, and a server started later or a computer nearby reaching a test's port are accepted costs. What they ruled is settled, and the defect stands until it is built.

Tried that day on macOS 27.3.1, once with the system's sandbox tool and once with srt 0.0.79 wrapping, rules added to the profile in both: a program inside talked to a port it had opened itself, on IPv4 and on IPv6, and could not get to one opened before, on the loopback address or on the computer's own. srt as shipped allowed neither. Nobody has yet tried a second computer connecting, abcd's test suite, or Linux.

A third cost stayed open that day: a launch may be listening on a free port off abcd's list when the person later aims a program at it, and the launch then gets what was sent. The product thinker accepted it on 2026-12-27 (dcn-2612271250550300), answering question (h) of spc-2610161751056096.

Left to do, in step 7 of spc-2610161751056096 under "Ports on this computer": the port rules, listening among them, the library route they need, and abcd's own tests run inside the fence.
