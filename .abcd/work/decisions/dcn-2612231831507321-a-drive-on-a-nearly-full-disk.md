---
id: dcn-2612231831507321
slug: a-drive-on-a-nearly-full-disk
date: 2026-12-23
door: two-way
risk: low
reverse: "Build the repair before the cut."
on_auto: true
---
2026-12-23 — A drive on a nearly full disk, iss-2612231831480238, is carried past the cut after v0.19.1: it takes the load gate's refusal for a fault of the lane, hands the finished lane back and opens the next one, and the code of the lane is kept. The full repair changes three places in the drive's landing path and was found on the evening of the release, no drive log so far shows a lane lost this way, and the behaviour is as old as v0.16.2, so the release makes nothing worse. Meanwhile a person keeps the disk above the floor before starting a drive, a lane handed back this way is taken again once its record changes, and the repair is the first thing built after the release.
