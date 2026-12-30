---
id: dcn-2612261317439293
slug: ports-on-this-computer-inside-the-fence
date: 2026-12-26
door: two-way
risk: high
reverse: "Record a new decision that shuts this computer's ports to fenced launches again and take the port rules out of the srt adapter's plan; a drive's fenced full check then cannot pass on a Mac."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md", ".abcd/development/specs/open/spc-2612261243535264-a-session-abcd-starts-can-be-held-to-one.md", ".abcd/development/intents/planned/itd-2612261012278427-a-session-abcd-starts-can-be-held-to-one.md"]
on_auto: true
---
2026-12-26 — Ports on this computer inside the fence, for iss-2612160833346777. The product thinker ruled on 26 December 2026 that fenced tests get to open ports here and talk to them, while every server already up when the fence was raised stays shut off. They took two costs knowingly: whatever starts serving afterwards can be reached, and a machine nearby may get through to a test's open port. This widens the answer to question (c) of spc-2610161751056096 (dcn-2610222041427241) that far and no further; the ruling on question (g), that a drive's full check runs fenced, is left as it was. The technical facilitator, on auto, adds that it holds for each fenced launch that runs tests, a held session and a drive's check among them; that the srt adapter builds it for both specifications; that the servers are listed at the last moment ahead of the fence; and that of the proxies listening then, only the launch's own stays open to it. After review the same day the technical facilitator, on auto, adds that a launch may listen neither on a port already in use nor on one of a list abcd ships of common service ports. A program that later trusts some other port, and finds a launch listening there, is a third cost: the product thinker was told of it, left it unaccepted that day, and accepted it on 2026-12-27 (dcn-2612271250550300).
