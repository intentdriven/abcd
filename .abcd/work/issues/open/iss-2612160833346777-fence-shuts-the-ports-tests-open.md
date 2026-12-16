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
remedy: "Put the choice to the product thinker before step 10 as a change to the answer to question (c) if the ports open, or to question (g) if they stay shut, with everything the setting reaches said in full, and build neither answer before it is given."
decision_needed: "May a fenced launch that runs tests open ports on this computer, knowing that it can then reach every server here, be reached through this computer's own network address (from another computer is to be expected where the firewall allows it, and was not tried), and through a server that passes traffic on reach addresses that are not on its list? If not, abcd's own tests that open a port do not run inside the fence, and a drive's full check cannot pass on a Mac."
---

Under the fence's planned network policy a test that opens a port on this computer is refused, so a fenced lane or a drive's fenced preflight cannot run abcd's own tests on macOS: of three packages tried with srt 0.0.83, two ended in a panic at the first such test and 310 of 436 tests never ran. With srt's allowLocalBinding on, the ports opened.

That setting does more than open a port, seen with it on under srt 0.0.79 and 0.0.83 (lab-261216075545-ba88380, P21). The launch reaches every server on this computer. A fenced program that listened on every interface was reached from outside the fence through the computer's own network address, so another computer on the network can be expected to reach it where the firewall lets it; that last part was not tried. And a plain forwarder on the computer carried the launch to a host that is not on the list, while the same host asked for straight was refused. With the setting off, 0.0.83 refused all three; under 0.0.79 only the servers were tried that way, and were refused.

So turning it on is not a detail to write down. With it on, the product thinker's answer to question (c), which addresses a fenced agent may reach, changes, and question (g), that a drive's full check runs inside the fence, can still hold. With it off, (c) holds and (g) cannot be met for abcd on a Mac. Nothing is settled and nothing is built yet.
