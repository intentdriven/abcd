---
id: dcn-2612231342048167
slug: for-a-repository-whose-cut-renders-no
date: 2026-12-23
door: two-way
risk: low
reverse: "run the suite at the source tree in the cut, now that a committed version is no longer reported as drift"
files: ["internal/core/launch/dryrun.go", "internal/surface/cli/launch_summary.go", "commands/launch.md"]
on_auto: true
---
2026-12-23 — For a repository whose cut renders no payload, the release preview says that the cut does not check what the preview would refuse on, and the cut is not made to run those checks. Ground: in a public repository a binary's or application's source is public from the push on, before any cut, so a scan in the cut would come too late to keep anything back; in a private repository that releases a binary this ground does not hold, and nothing checks which of the two it is; saying plainly that the cut does not check is what is owed now. Cost: a finding the preview lists is released if nobody settles it before the cut.
