---
id: dcn-2612160445115549
slug: a-fenced-opencode-launch-never-sees-the
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change the sandbox spec's steps that cite it."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — A fenced opencode launch never sees the person's own opencode credential file (itd-2610161621364075). The plan reached that file through a read-only link from the launch's data folder, while no read entry named it, and it holds the sign-in of every provider the person uses. Rule: the link is dropped and the file is denied by name. A launch gets one of two things: the one key its route's provider needs, by the environment, as the model comparison gives a try only its own route's key; or a sign-in for that one provider that the person puts by hand into a folder abcd keeps for it, as for claude on a Mac, judged by the same look at owner, mode and links, and never read, stored or passed on by abcd. Cost: a sign-in that lives only in the person's own credential file does not work in a fenced launch until the person does one of the two, and the readiness check names it with that step. Not settled: whether opencode signs in from a file reached that way and can renew it there. Step 1 measures it, and where it cannot, such a provider needs a key. dcn-2612160516251989 says when a launch needs neither, and what configuration it gets.
