---
id: dcn-2612160420522891
slug: srt-stays-the-first-fence-for-the-agents
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision naming the fence that replaces srt, and write its adapter behind the fence seam."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — srt stays the first fence for the agents abcd starts (spc-2610161751056096, technical facilitator, on auto). This answers dcn-2612080935327070, in which the person had the sandbox lab re-run before the fence was chosen, and the reopening in dcn-2612111936506316. The re-run is lab-261216035315-9bbc87f of 2026-12-16, on macOS, with srt 0.0.79 and 0.0.83 and nono 0.83.0 all run on this machine, its criteria and weights written and hashed before the first probe. Both tools pass all eight hard criteria. On the graded ones srt has 45 of 100 and nono 35, and nono needed a lead of 10 to replace it. How near it was depends on the weights: without the four for advisories, network default, breaking releases and abcd's own probes, nono leads 67 to 56, a lead that would have been enough; with published advisories alone, srt leads 70 to 43. srt's largest single loss, 25 of the 55 points it drops, is that fixes it released without an advisory count against it. nono needed rules of abcd's own to carry the policy, and the details are kept in the lab. Not run: anything on Linux, and any real agent session. What reopens it: the Linux half of the probes going against srt, or a hole in srt that no setting or check of abcd's closes; nono stays the named second adapter. One count is corrected: 17 is every advisory nono has ever published, five of them High, and not those of the six weeks before 7 December, which hold five, two of them High.
