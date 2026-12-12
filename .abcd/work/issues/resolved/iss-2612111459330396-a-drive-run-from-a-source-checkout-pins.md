---
schema_version: 1
id: "iss-2612111459330396"
slug: "a-drive-run-from-a-source-checkout-pins"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "At drive start, copy the binary the drive runs to a private, read-only path under the drive's own state and run every stage from that copy, so a relink of the checkout's build cannot change what the drive runs"
resolution: "A drive now copies the binary it started from into a private, read-only file under .abcd/.work.local/run/drive-bin/ as it starts, runs every stage, hook and abcd call from that copy, and pins the copy, so a relink of the checkout's build, a newer dogfood build or an update of the installed file changes nothing the drive runs; the copy still stops the drive if it changes, and is removed as the drive ends"
impact: fix
---
A drive pins the bytes of the binary it started from, the one path os.Executable names (nothing on a stage's PATH adds another abcd to what it pins), and stops at its next check once they change. The drive started at 10:29 on 11 Dec ran a build newer than v0.18.2 (its log carries the plan's stop line and the eligible count, which v0.18.2 does not print), so it was started from a build of the repository rather than the installed release: the checkout's shared build (.abcd/.work.local/bin/abcd, which any scripts/abcd.sh call in that checkout relinks) and a dogfood build are both replaced while a drive runs. At 14:46, just after the lane's landing preflight had passed in 1h28m, the check found abcd's binary changed, and the drive ended 4h20m in, leaving that lane on its branch.
