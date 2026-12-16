---
id: dcn-2612160445114412
slug: a-drive-writes-a-fenced-preflight-s
date: 2026-12-16
door: two-way
risk: low
reverse: "Record a decision that replaces this one, and change the sandbox spec's steps that cite it."
files: [".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"]
on_auto: true
---
2026-12-16 — A drive writes a fenced preflight's receipt itself, outside the fence, and takes none from the checkout the preflight ran in (itd-2610161621364075). Why: that receipt is a plain file in a folder the lane's own tests can write, and the fence program exits 0 when its command was ended by SIGTERM, so a file a test left could stand for a preflight that never finished. Rule: the drive starts the preflight under a shell that first reads one random word from standard input, runs the preflight with no input of its own, and then prints the word with the exit status. The word is in no argument, variable or file. The preflight passed only where the wrapper exited 0, the output holds that word with status 0, the drive itself ended nothing, and its checkout still holds the head. Then the drive writes the receipt into the main checkout's local tier. What the checkout's own receipt says about reuse and times may be copied below the drive's lines as a report, and is never read as a pass. Limit: the tests run beside the preflight that judges them, so code written to deceive its own checks is not stopped by this; CI checks the pushed commit again and is the authority.
